package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/bun"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/utils"
)

// --- Category ---

func (u *DB) CreateCategory(ctx context.Context, category domain.BlogCategory) (*domain.BlogCategory, error) {
	category.ID = u.snowflakeNode.GenerateID()
	_, err := u.db.NewInsert().Model(&category).Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("category not saved: %v", err)
	}
	return &category, nil
}

func (u *DB) GetCategory(ctx context.Context, id string) (*domain.BlogCategory, error) {
	category := &domain.BlogCategory{}
	err := u.cache.Get(utils.CacheKeyCategoryPrefix+id, category)
	if err == nil {
		return category, nil
	}

	err = u.db.NewSelect().Model(category).Where("bc.id = ?", id).Limit(1).Scan(ctx)
	if err == sql.ErrNoRows {
		return nil, errors.New("category not found")
	}
	u.cache.Set(utils.CacheKeyCategoryPrefix+id, category, time.Duration(utils.CacheTTLOneWeek)*time.Second)
	return category, err
}

func (u *DB) GetCategoryBySlug(ctx context.Context, slug string) (*domain.BlogCategory, error) {
	category := &domain.BlogCategory{}
	err := u.db.NewSelect().Model(category).Where("bc.slug = ?", slug).Limit(1).Scan(ctx)
	if err == sql.ErrNoRows {
		return nil, errors.New("category not found")
	}
	return category, err
}

func (u *DB) ListCategories(ctx context.Context) ([]*domain.BlogCategoryWithPostCount, error) {
	var categories []*domain.BlogCategoryWithPostCount
	err := u.db.NewSelect().
		Model((*domain.BlogCategory)(nil)).
		ColumnExpr("bc.*").
		ColumnExpr("COUNT(bp.id) AS post_count").
		Join("LEFT JOIN blog_posts AS bp ON bp.category_id = bc.id").
		GroupExpr("bc.id").
		OrderExpr("bc.created_at ASC").
		Scan(ctx, &categories)
	if err != nil {
		return nil, fmt.Errorf("categories not found: %v", err)
	}
	return categories, nil
}

// ListCategoriesCursor returns categories using cursor-based pagination
func (u *DB) ListCategoriesCursor(ctx context.Context, cursor string, limit int) ([]*domain.BlogCategoryWithPostCount, *string, error) {

	var cursorID string
	if cursor != "" {
		id, err := utils.DecodeCursor(cursor)
		if err != nil {
			return nil, nil, err
		}
		cursorID = id
	}

	var categories []*domain.BlogCategoryWithPostCount
	query := u.db.NewSelect().
		Model((*domain.BlogCategory)(nil)).
		ColumnExpr("bc.*").
		ColumnExpr("COUNT(bp.id) AS post_count").
		Join("LEFT JOIN blog_posts AS bp ON bp.category_id = bc.id").
		GroupExpr("bc.id").
		OrderExpr("bc.created_at ASC", "bc.id ASC")

	if cursorID != "" {
		cursorCat := &domain.BlogCategory{}
		err := u.db.NewSelect().Model(cursorCat).Where("id = ?", cursorID).Limit(1).Scan(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("cursor category not found: %v", err)
		}
		query = query.Where("(bc.created_at, bc.id) > (?, ?)", cursorCat.CreatedAt, cursorID)
	}

	err := query.Limit(limit+1).Scan(ctx, &categories)
	if err != nil {
		return nil, nil, fmt.Errorf("categories not found: %v", err)
	}

	var nextCursor *string
	if len(categories) > limit {
		categories = categories[:limit]
		nextCursor = utils.StringPtr(utils.EncodeCursor(categories[len(categories)-1].ID))
	}

	return categories, nextCursor, nil
}

func (u *DB) UpdateCategory(ctx context.Context, category domain.BlogCategory) (*domain.BlogCategory, error) {
	_, err := u.db.NewUpdate().Model(&category).WherePK().Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("category not updated: %v", err)
	}
	u.cache.Delete(utils.CacheKeyCategoryPrefix + category.ID) // Invalidate cache
	return &category, nil
}

func (u *DB) DeleteCategory(ctx context.Context, id string) error {
	category := &domain.BlogCategory{}
	res, err := u.db.NewDelete().Model(category).Where("id = ?", id).Exec(ctx)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("category not found")
	}
	u.cache.Delete(utils.CacheKeyCategoryPrefix + id) // Invalidate cache
	return nil
}

// --- Post ---

func (u *DB) CreatePost(ctx context.Context, post domain.BlogPost, tagIDs []string) (*domain.BlogPost, error) {
	post.ID = u.snowflakeNode.GenerateID()

	_, err := u.db.NewInsert().Model(&post).Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("post not saved: %v", err)
	}
	if err := u.AttachTags(ctx, post.ID, tagIDs); err != nil {
		return nil, fmt.Errorf("tags not attached: %v", err)
	}
	return u.GetPost(ctx, post.ID)
}

func (u *DB) GetPost(ctx context.Context, id string) (*domain.BlogPost, error) {
	return u.findPost(ctx, id, "bp.id = ?")
}

func (u *DB) GetPostBySlug(ctx context.Context, slug string) (*domain.BlogPost, error) {
	return u.findPost(ctx, slug, "bp.slug = ?")
}

// findPost loads a post by a unique key, through the cache. Tags are always read
// fresh so renaming or deleting a tag never leaves stale data on a cached post.
func (u *DB) findPost(ctx context.Context, key, where string) (*domain.BlogPost, error) {
	post := &domain.BlogPost{}
	if err := u.cache.Get(utils.CacheKeyPostPrefix+key, post); err != nil {
		post = &domain.BlogPost{}
		err := u.db.NewSelect().Model(post).Where(where, key).Limit(1).Scan(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrBlogPostNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("failed to load post: %w", err)
		}
		u.cache.Set(utils.CacheKeyPostPrefix+key, post, time.Duration(utils.CacheTTLOneWeek)*time.Second)
	}
	if err := u.loadPostTags(ctx, post); err != nil {
		return nil, err
	}
	return post, nil
}

// loadPostTags fills Tags and TagIDs on the given posts with a single query.
func (u *DB) loadPostTags(ctx context.Context, posts ...*domain.BlogPost) error {
	if len(posts) == 0 {
		return nil
	}
	ids := make([]string, 0, len(posts))
	byID := make(map[string]*domain.BlogPost, len(posts))
	for _, post := range posts {
		post.Tags = []domain.BlogPostTagInfo{}
		post.TagIDs = []string{}
		ids = append(ids, post.ID)
		byID[post.ID] = post
	}

	var rows []struct {
		PostID string `bun:"post_id"`
		ID     string `bun:"id"`
		Name   string `bun:"name"`
		Slug   string `bun:"slug"`
	}
	err := u.db.NewSelect().
		TableExpr("blog_post_tags AS bpt").
		ColumnExpr("bpt.post_id, tg.id, tg.name, tg.slug").
		Join("JOIN tags AS tg ON tg.id = bpt.tag_id").
		Where("bpt.post_id IN (?)", bun.In(ids)).
		OrderExpr("tg.name ASC").
		Scan(ctx, &rows)
	if err != nil {
		return fmt.Errorf("failed to load post tags: %w", err)
	}
	for _, row := range rows {
		post := byID[row.PostID]
		post.Tags = append(post.Tags, domain.BlogPostTagInfo{ID: row.ID, Name: row.Name, Slug: row.Slug})
		post.TagIDs = append(post.TagIDs, row.ID)
	}
	return nil
}

func (u *DB) ListPosts(ctx context.Context, filter domain.BlogPostFilter) ([]*domain.BlogPost, int, error) {

	applyFilters := func(q *bun.SelectQuery) *bun.SelectQuery {
		if filter.Status != "" {
			q = q.Where("bp.status = ?", filter.Status)
		}
		if filter.PublicOnly {
			q = q.Where("bp.visibility NOT IN (?)", bun.In([]domain.PostVisibility{
				domain.PostVisibilityPrivate, domain.PostVisibilityMembers,
			}))
		}
		if filter.CategoryID != nil {
			q = q.Where("bp.category_id = ?", *filter.CategoryID)
		}
		if filter.Tag != "" {
			q = q.Join("JOIN blog_post_tags bpt ON bpt.post_id = bp.id").
				Join("JOIN tags tg ON tg.id = bpt.tag_id").
				Where("tg.slug = ?", filter.Tag)
		}
		return q
	}

	total, err := applyFilters(u.db.NewSelect().Model((*domain.BlogPost)(nil))).Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	posts := []*domain.BlogPost{} // an empty list must encode as [], not null
	offset := (filter.Page - 1) * filter.Limit
	order := "bp.created_at DESC, bp.id DESC"
	if filter.PublicOnly {
		order = "COALESCE(bp.published_at, bp.created_at) DESC, bp.id DESC"
	}
	err = applyFilters(u.db.NewSelect().Model(&posts)).
		OrderExpr(order).
		Limit(filter.Limit).
		Offset(offset).
		Scan(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("posts not found: %v", err)
	}
	if err := u.loadPostTags(ctx, posts...); err != nil {
		return nil, 0, err
	}
	return posts, total, nil
}

// ListPostsCursor returns posts using cursor-based pagination
func (u *DB) ListPostsCursor(ctx context.Context, filter domain.BlogPostFilter, cursor string, limit int) ([]*domain.BlogPost, *string, int, error) {

	applyFilters := func(q *bun.SelectQuery) *bun.SelectQuery {
		if filter.Status != "" {
			q = q.Where("bp.status = ?", filter.Status)
		}
		if filter.CategoryID != nil {
			q = q.Where("bp.category_id = ?", *filter.CategoryID)
		}
		if filter.Tag != "" {
			q = q.Join("JOIN blog_post_tags bpt ON bpt.post_id = bp.id").
				Join("JOIN tags tg ON tg.id = bpt.tag_id").
				Where("tg.slug = ?", filter.Tag)
		}
		return q
	}

	total, err := applyFilters(u.db.NewSelect().Model((*domain.BlogPost)(nil))).Count(ctx)
	if err != nil {
		return nil, nil, 0, err
	}

	var cursorID string
	if cursor != "" {
		id, err := utils.DecodeCursor(cursor)
		if err != nil {
			return nil, nil, 0, err
		}
		cursorID = id
	}

	var posts []*domain.BlogPost
	query := applyFilters(u.db.NewSelect().Model(&posts)).
		Order("bp.created_at DESC", "bp.id DESC")

	if cursorID != "" {
		cursorPost := &domain.BlogPost{}
		err := u.db.NewSelect().Model(cursorPost).Where("id = ?", cursorID).Limit(1).Scan(ctx)
		if err != nil {
			return nil, nil, 0, fmt.Errorf("cursor post not found: %v", err)
		}
		query = query.Where("(bp.created_at, bp.id) < (?, ?)", cursorPost.CreatedAt, cursorID)
	}

	err = query.Limit(limit + 1).Scan(ctx)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("posts not found: %v", err)
	}

	var nextCursor *string
	hasMore := len(posts) > limit
	if hasMore {
		posts = posts[:limit]
		nextCursor = utils.StringPtr(utils.EncodeCursor(posts[len(posts)-1].ID))
	}

	if err := u.loadPostTags(ctx, posts...); err != nil {
		return nil, nil, 0, err
	}
	return posts, nextCursor, total, nil
}

func (u *DB) UpdatePost(ctx context.Context, post domain.BlogPost, tagIDs []string) error {
	// The slug may be changing, so remember the old one to drop its cache entry.
	oldSlug, err := u.postSlug(ctx, post.ID)
	if err != nil {
		return err
	}
	_, err = u.db.NewUpdate().Model(&post).WherePK().Exec(ctx)
	if err != nil {
		return fmt.Errorf("post not updated: %v", err)
	}
	if tagIDs != nil {
		if err := u.DetachTags(ctx, post.ID); err != nil {
			return fmt.Errorf("failed to detach tags: %v", err)
		}
		if err := u.AttachTags(ctx, post.ID, tagIDs); err != nil {
			return fmt.Errorf("failed to attach tags: %v", err)
		}
	}
	u.invalidatePost(post.ID, oldSlug, post.Slug)
	return nil
}

func (u *DB) DeletePost(ctx context.Context, id string) error {
	slug, err := u.postSlug(ctx, id)
	if err != nil {
		return err
	}
	post := &domain.BlogPost{}
	res, err := u.db.NewDelete().Model(post).Where("id = ?", id).Exec(ctx)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("post not found")
	}
	u.invalidatePost(id, slug)
	return nil
}

func (u *DB) postSlug(ctx context.Context, id string) (string, error) {
	var slug string
	err := u.db.NewSelect().Model((*domain.BlogPost)(nil)).Column("slug").Where("bp.id = ?", id).Scan(ctx, &slug)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrBlogPostNotFound
	}
	return slug, err
}

// invalidatePost drops every cache entry a post can be stored under.
func (u *DB) invalidatePost(keys ...string) {
	for _, key := range keys {
		u.cache.Delete(utils.CacheKeyPostPrefix + key)
	}
}

func (u *DB) IncrementViewCount(id string) error {
	ctx := context.Background()
	_, err := u.db.NewUpdate().TableExpr("blog_posts").
		Set("view_count = view_count + 1").
		Where("id = ?", id).
		Exec(ctx)
	return err
}

func (u *DB) CountPostsByCategory(ctx context.Context, categoryID string) (int, error) {
	count, err := u.db.NewSelect().Model((*domain.BlogPost)(nil)).Where("bp.category_id = ?", categoryID).Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count posts by category: %v", err)
	}
	return count, nil
}

func (u *DB) GetTagByID(ctx context.Context, id string) (*domain.Tag, error) {
	tag := &domain.Tag{}
	err := u.db.NewSelect().Model(tag).Where("t.id = ?", id).Limit(1).Scan(ctx)
	if err == sql.ErrNoRows {
		return nil, errors.New("tag not found")
	}
	return tag, err
}

func (u *DB) DeleteTag(ctx context.Context, id string) error {
	tag := &domain.Tag{}
	res, err := u.db.NewDelete().Model(tag).Where("id = ?", id).Exec(ctx)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("tag not found")
	}
	return nil
}
