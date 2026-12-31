package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/utils"
)

func (u *DB) CreateTask(ctx context.Context, task domain.Task) (*domain.Task, error) {
	task.ID = u.snowflakeNode.GenerateID()
	_, err := u.db.NewInsert().Model(&task).Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("task not saved: %v", err)
	}
	return &task, nil
}

func (u *DB) GetTaskByID(ctx context.Context, id string) (*domain.Task, error) {
	task := &domain.Task{}
	err := u.db.NewSelect().Model(task).Where("t.id = ?", id).Limit(1).Scan(ctx)
	if err == sql.ErrNoRows {
		return nil, errors.New("task not found")
	}
	return task, err
}

// GetTaskByOwner returns the task only if ownerID created it.
func (u *DB) GetTaskByOwner(ctx context.Context, ownerID, id string) (*domain.Task, error) {
	return u.findTask(ctx, id, "t.created_by = ?", ownerID)
}

// GetTaskVisibleTo returns the task only if userID created it or is assigned to it.
func (u *DB) GetTaskVisibleTo(ctx context.Context, userID, id string) (*domain.Task, error) {
	return u.findTask(ctx, id, taskVisibleTo, userID, userID)
}

const taskVisibleTo = "(t.created_by = ? OR t.assignee_id = ?)"

func (u *DB) findTask(ctx context.Context, id, condition string, args ...interface{}) (*domain.Task, error) {
	task := &domain.Task{}
	err := u.db.NewSelect().Model(task).Where("t.id = ?", id).Where(condition, args...).Limit(1).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("task not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}
	return task, nil
}

func (u *DB) GetTaskByTaskID(ctx context.Context, taskID string) (*domain.Task, error) {
	task := &domain.Task{}
	err := u.db.NewSelect().Model(task).Where("t.task_id = ?", taskID).Limit(1).Scan(ctx)
	if err == sql.ErrNoRows {
		return nil, errors.New("task not found")
	}
	return task, err
}

func (u *DB) UpdateTask(ctx context.Context, id string, updates domain.Task) (*domain.Task, error) {
	updates.ID = id
	_, err := u.db.NewUpdate().Model(&updates).WherePK().Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("task not updated: %v", err)
	}
	return u.GetTaskByID(ctx, id)
}

func (u *DB) DeleteTask(ctx context.Context, id string) error {
	task := &domain.Task{ID: id}
	_, err := u.db.NewDelete().Model(task).WherePK().Exec(ctx)
	if err != nil {
		return fmt.Errorf("task not deleted: %v", err)
	}
	return nil
}

func (u *DB) ListTasks(ctx context.Context, filter domain.TaskFilter) ([]*domain.Task, int, error) {
	tasks := make([]*domain.Task, 0)
	query := u.db.NewSelect().Model(&tasks)

	if filter.Status != "" {
		query = query.Where("t.status = ?", filter.Status)
	}
	if filter.Label != "" {
		query = query.Where("t.label = ?", filter.Label)
	}
	if filter.Priority != "" {
		query = query.Where("t.priority = ?", filter.Priority)
	}
	if filter.VisibleTo != "" {
		query = query.Where(taskVisibleTo, filter.VisibleTo, filter.VisibleTo)
	}
	if filter.CreatedBy != "" {
		query = query.Where("t.created_by = ?", filter.CreatedBy)
	}

	total, err := query.Order("t.created_at DESC").Offset((filter.Page - 1) * filter.Limit).Limit(filter.Limit).ScanAndCount(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("tasks not found: %v", err)
	}

	return tasks, total, nil
}

// ListTasksCursor returns tasks using cursor-based pagination
func (u *DB) ListTasksCursor(ctx context.Context, filter domain.TaskFilter, cursor string, limit int) ([]*domain.Task, *string, int, error) {

	var cursorID string
	if cursor != "" {
		id, err := utils.DecodeCursor(cursor)
		if err != nil {
			return nil, nil, 0, err
		}
		cursorID = id
	}

	var tasks []*domain.Task
	query := u.db.NewSelect().Model(&tasks)

	if filter.Status != "" {
		query = query.Where("t.status = ?", filter.Status)
	}
	if filter.Label != "" {
		query = query.Where("t.label = ?", filter.Label)
	}
	if filter.Priority != "" {
		query = query.Where("t.priority = ?", filter.Priority)
	}
	if filter.VisibleTo != "" {
		query = query.Where(taskVisibleTo, filter.VisibleTo, filter.VisibleTo)
	}
	if filter.CreatedBy != "" {
		query = query.Where("t.created_by = ?", filter.CreatedBy)
	}

	queryCount := query.Clone()
	query = query.Order("t.created_at DESC", "t.id DESC")

	if cursorID != "" {
		cursorTask := &domain.Task{}
		err := u.db.NewSelect().Model(cursorTask).Where("t.id = ?", cursorID).Limit(1).Scan(ctx)
		if err != nil {
			return nil, nil, 0, fmt.Errorf("cursor task not found: %v", err)
		}
		query = query.Where("(t.created_at, t.id) < (?, ?)", cursorTask.CreatedAt, cursorID)
	}

	err := query.Limit(limit + 1).Scan(ctx)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("tasks not found: %v", err)
	}

	var nextCursor *string
	if len(tasks) > limit {
		tasks = tasks[:limit]
		nextCursor = utils.StringPtr(utils.EncodeCursor(tasks[len(tasks)-1].ID))
	}

	total, _ := queryCount.Count(ctx)
	return tasks, nextCursor, total, nil
}

func (u *DB) ListAllTasks(ctx context.Context) ([]*domain.Task, error) {
	tasks := make([]*domain.Task, 0)
	err := u.db.NewSelect().Model(&tasks).Order("t.created_at DESC").Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("tasks not found: %v", err)
	}
	return tasks, nil
}

func (u *DB) CountTasksByStatus(ctx context.Context, ownerID string, status domain.TaskStatus) (int, error) {
	count, err := u.db.NewSelect().Model((*domain.Task)(nil)).Where("status = ? AND created_by = ?", status, ownerID).Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count tasks: %v", err)
	}
	return count, nil
}

func (u *DB) CountTasksByPriority(ctx context.Context, ownerID string, priority domain.TaskPriority) (int, error) {
	count, err := u.db.NewSelect().Model((*domain.Task)(nil)).Where("priority = ? AND created_by = ?", priority, ownerID).Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count tasks: %v", err)
	}
	return count, nil
}

func (u *DB) ListDueReminderTasks(ctx context.Context, before time.Time) ([]*domain.Task, error) {
	tasks := make([]*domain.Task, 0)
	err := u.db.NewSelect().Model(&tasks).
		Where("t.enable_notice = true").
		Where("t.reminder_at IS NOT NULL").
		Where("t.reminder_at >= ?", before).
		Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("due reminder tasks not found: %v", err)
	}
	return tasks, nil
}

func (u *DB) GetCount(ctx context.Context) (int, error) {
	count, err := u.db.NewSelect().Model((*domain.Task)(nil)).Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count tasks: %v", err)
	}
	return count, nil
}
