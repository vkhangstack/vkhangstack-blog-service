package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/uptrace/bun/driver/pgdriver"

	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
)

func (u *DB) CreateSocialPost(ctx context.Context, post domain.SocialPost) (*domain.SocialPost, error) {
	post.ID = u.snowflakeNode.GenerateID()
	if _, err := u.db.NewInsert().Model(&post).Exec(ctx); err != nil {
		return nil, socialPostSaveError(err)
	}
	return &post, nil
}

func (u *DB) GetSocialPost(ctx context.Context, id string) (*domain.SocialPost, error) {
	return u.findSocialPost(ctx, "sp.id = ?", id)
}

func (u *DB) GetPublishedSocialPostBySlug(ctx context.Context, slug string) (*domain.SocialPost, error) {
	return u.findSocialPost(ctx, "sp.slug = ? AND sp.published_at IS NOT NULL", slug)
}

func (u *DB) findSocialPost(ctx context.Context, where, arg string) (*domain.SocialPost, error) {
	post := &domain.SocialPost{}
	err := u.db.NewSelect().Model(post).Where(where, arg).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrSocialPostNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to load social post: %w", err)
	}
	return post, nil
}

func (u *DB) ListSocialPosts(ctx context.Context, filter domain.SocialPostFilter) ([]*domain.SocialPost, int, error) {
	posts := []*domain.SocialPost{} // an empty list must encode as [], not null
	query := u.db.NewSelect().Model(&posts)
	if filter.PublishedOnly {
		query = query.Where("sp.published_at IS NOT NULL")
	}
	total, err := query.
		OrderExpr("COALESCE(sp.published_at, sp.created_at) DESC, sp.id DESC").
		Limit(filter.Limit).
		Offset((filter.Page - 1) * filter.Limit).
		ScanAndCount(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list social posts: %w", err)
	}
	return posts, total, nil
}

func (u *DB) UpdateSocialPost(ctx context.Context, post domain.SocialPost) error {
	if _, err := u.db.NewUpdate().Model(&post).WherePK().Exec(ctx); err != nil {
		return socialPostSaveError(err)
	}
	return nil
}

func (u *DB) DeleteSocialPost(ctx context.Context, id string) error {
	res, err := u.db.NewDelete().Model((*domain.SocialPost)(nil)).Where("id = ?", id).Exec(ctx)
	if err != nil {
		return fmt.Errorf("social post not deleted: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrSocialPostNotFound
	}
	return nil
}

// socialPostSaveError recognizes a taken slug, the only unique column clients set.
func socialPostSaveError(err error) error {
	var pgErr pgdriver.Error
	if errors.As(err, &pgErr) && pgErr.Field('C') == "23505" {
		return domain.ErrSocialPostSlugExists
	}
	return fmt.Errorf("social post not saved: %w", err)
}
