package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
)

func (u *DB) CreateTextFeed(ctx context.Context, feed domain.TextFeed) (*domain.TextFeed, error) {
	feed.ID = u.snowflakeNode.GenerateID()
	if _, err := u.db.NewInsert().Model(&feed).Exec(ctx); err != nil {
		return nil, fmt.Errorf("text feed not saved: %w", err)
	}
	return &feed, nil
}

func (u *DB) GetTextFeed(ctx context.Context, id string) (*domain.TextFeed, error) {
	feed := &domain.TextFeed{}
	err := u.db.NewSelect().Model(feed).Where("tf.id = ?", id).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTextFeedNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to load text feed: %w", err)
	}
	return feed, nil
}

func (u *DB) ListTextFeeds(ctx context.Context, filter domain.TextFeedFilter) ([]*domain.TextFeed, int, error) {
	feeds := []*domain.TextFeed{} // an empty list must encode as [], not null
	query := u.db.NewSelect().Model(&feeds)
	if filter.PublishedOnly {
		query = query.Where("tf.published_at IS NOT NULL")
	}
	total, err := query.
		OrderExpr("COALESCE(tf.published_at, tf.created_at) DESC, tf.id DESC").
		Limit(filter.Limit).
		Offset((filter.Page - 1) * filter.Limit).
		ScanAndCount(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list text feeds: %w", err)
	}
	return feeds, total, nil
}

func (u *DB) UpdateTextFeed(ctx context.Context, feed domain.TextFeed) error {
	if _, err := u.db.NewUpdate().Model(&feed).WherePK().Exec(ctx); err != nil {
		return fmt.Errorf("text feed not updated: %w", err)
	}
	return nil
}

func (u *DB) DeleteTextFeed(ctx context.Context, id string) error {
	res, err := u.db.NewDelete().Model((*domain.TextFeed)(nil)).Where("id = ?", id).Exec(ctx)
	if err != nil {
		return fmt.Errorf("text feed not deleted: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrTextFeedNotFound
	}
	return nil
}
