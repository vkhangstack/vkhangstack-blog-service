package repository

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/utils"
)

func (u *DB) CreateNote(ctx context.Context, note domain.Note) (*domain.Note, error) {
	note.ID = u.snowflakeNode.GenerateID()
	_, err := u.db.NewInsert().Model(&note).Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("note not saved: %v", err)
	}

	return &note, nil
}

func (u *DB) GetNoteByID(ctx context.Context, authorID, id string) (*domain.Note, error) {
	note := &domain.Note{}
	err := u.db.NewSelect().Model(note).Where("n.id = ? AND n.created_by = ?", id, authorID).Limit(1).Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("note not found: %v", err)
	}
	return note, nil
}

func (u *DB) ListNotes(ctx context.Context, filter domain.NoteFilter) ([]*domain.NoteHasTag, int, error) {
	var notes []*domain.Note
	query := u.db.NewSelect().Model(&notes)

	if filter.Status != nil {
		query = query.Where("n.status = ?", *filter.Status)
	}

	if filter.CreatedBy != nil && *filter.CreatedBy != "" {
		query = query.Where("n.created_by = ?", *filter.CreatedBy)
	}

	if filter.Title != nil && *filter.Title != "" {
		query = query.Where("n.title ILIKE ?", "%"+*filter.Title+"%")
	}

	total, err := query.Order("n.created_at DESC").Offset((filter.Page - 1) * filter.Limit).Limit(filter.Limit).ScanAndCount(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list notes: %v", err)
	}
	var noteIDs []string

	for _, note := range notes {
		noteIDs = append(noteIDs, note.ID)
	}

	tags, err := u.getTagsForNotes(ctx, noteIDs)

	var noteMap = []*domain.NoteHasTag{}
	for _, note := range notes {
		noteMap = append(noteMap, &domain.NoteHasTag{
			Note: note,
			Tags: tags[note.ID],
		})
	}

	return noteMap, total, nil
}

func (u *DB) UpdateNote(ctx context.Context, id string, updates domain.Note) error {
	updates.ID = id
	_, err := u.db.NewUpdate().Model(&updates).WherePK().Exec(ctx)
	if err != nil {
		return fmt.Errorf("note not updated: %v", err)
	}
	return nil
}

func (u *DB) DeleteNote(ctx context.Context, id string) error {
	note := &domain.Note{ID: id}
	_, err := u.db.NewDelete().Model(note).WherePK().Exec(ctx)
	if err != nil {
		return fmt.Errorf("note not deleted: %v", err)
	}
	return nil
}

func (u *DB) ListNotesCursor(ctx context.Context, filter domain.NoteFilter, cursor string, limit int) ([]*domain.NoteHasTag, *string, int, error) {
	var cursorID string
	if cursor != "" {
		id, err := utils.DecodeCursor(cursor)
		if err != nil {
			return nil, nil, 0, err
		}
		cursorID = id
	}

	var notes []*domain.Note
	query := u.db.NewSelect().Model(&notes)

	if filter.Status != nil {
		query = query.Where("n.status = ?", *filter.Status)
	}
	if filter.CreatedBy != nil && *filter.CreatedBy != "" {
		query = query.Where("n.created_by = ?", *filter.CreatedBy)
	}
	if filter.Title != nil && *filter.Title != "" {
		query = query.Where("n.title ILIKE ?", "%"+*filter.Title+"%")
	}

	queryCount := query.Clone()
	query = query.Order("n.created_at DESC", "n.id DESC")

	if cursorID != "" {
		cursorNote := &domain.Note{}
		err := u.db.NewSelect().Model(cursorNote).Where("n.id = ?", cursorID).Limit(1).Scan(ctx)
		if err != nil {
			return nil, nil, 0, fmt.Errorf("cursor note not found: %v", err)
		}
		query = query.Where("(n.created_at, n.id) < (?, ?)", cursorNote.CreatedAt, cursorID)
	}

	err := query.Limit(limit + 1).Scan(ctx)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("notes not found: %v", err)
	}

	var nextCursor *string
	var noteIDs []string

	if len(notes) > limit {
		notes = notes[:limit]
		nextCursor = utils.StringPtr(utils.EncodeCursor(notes[len(notes)-1].ID))
	}
	total, _ := queryCount.Count(ctx)

	for _, note := range notes {
		noteIDs = append(noteIDs, note.ID)
	}

	tags, err := u.getTagsForNotes(ctx, noteIDs)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("failed to get tags for notes: %v", err)
	}
	var noteMap = []*domain.NoteHasTag{}
	for _, note := range notes {
		noteMap = append(noteMap, &domain.NoteHasTag{
			Note: note,
			Tags: tags[note.ID],
		})
	}
	return noteMap, nextCursor, total, nil
}

func (u *DB) AttachNoteTags(ctx context.Context, noteID string, tagIDs []string) error {
	if len(tagIDs) == 0 {
		return nil
	}
	joins := make([]domain.NoteTag, 0, len(tagIDs))
	for _, tagID := range tagIDs {
		joins = append(joins, domain.NoteTag{NoteID: noteID, TagID: tagID})
	}
	_, err := u.db.NewInsert().Model(&joins).On("CONFLICT DO NOTHING").Exec(ctx)
	return err
}

func (u *DB) DetachNoteTags(ctx context.Context, noteID string) error {
	_, err := u.db.NewDelete().Model((*domain.NoteTag)(nil)).Where("note_id = ?", noteID).Exec(ctx)
	return err
}

func (u *DB) getTagsForNotes(ctx context.Context, noteIDs []string) (map[string][]*domain.TagView, error) {
	if len(noteIDs) == 0 {
		return map[string][]*domain.TagView{}, nil
	}

	var rows []domain.NoteTagRow

	subq := u.db.NewSelect().
		Model((*domain.NoteTag)(nil)).
		ColumnExpr("note_id, tag_id").
		Where("note_id IN (?)", bun.List(noteIDs))

	err := u.db.NewSelect().
		TableExpr("tags AS t").
		ColumnExpr("nt.note_id").
		ColumnExpr("t.id").
		ColumnExpr("t.name").
		ColumnExpr("t.slug").
		Join("JOIN (?) AS nt ON nt.tag_id = t.id", subq).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("failed to get tags for notes: %w", err)
	}

	tagMap := make(map[string][]*domain.TagView, len(noteIDs))

	for _, id := range noteIDs {
		tagMap[id] = make([]*domain.TagView, 0)
	}

	for _, r := range rows {
		if _, ok := tagMap[r.NoteID]; !ok {
			// nếu bạn chỉ quan tâm những noteIDs đã cho
			continue
		}

		tagMap[r.NoteID] = append(tagMap[r.NoteID], &domain.TagView{
			ID:   r.ID,
			Name: r.Name,
			Slug: r.Slug,
		})
	}

	return tagMap, nil
}
