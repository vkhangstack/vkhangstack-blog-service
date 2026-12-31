package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/uptrace/bun"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
)

func (u *DB) insertAIChatMessages(ctx context.Context, tx bun.Tx, chatID string, messages []*domain.AIChatMessage) error {
	for _, message := range messages {
		message.ID = u.snowflakeNode.GenerateID()
		message.ChatID = chatID
	}
	if _, err := tx.NewInsert().Model(&messages).Exec(ctx); err != nil {
		return fmt.Errorf("ai chat messages not saved: %w", err)
	}
	return nil
}

// CreateAIChat stores a chat together with its first messages.
func (u *DB) CreateAIChat(ctx context.Context, chat domain.AIChat, messages []*domain.AIChatMessage) (*domain.AIChat, error) {
	chat.ID = u.snowflakeNode.GenerateID()
	chat.CreatedAt = time.Now()
	chat.UpdatedAt = chat.CreatedAt
	err := u.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&chat).Exec(ctx); err != nil {
			return fmt.Errorf("ai chat not saved: %w", err)
		}
		return u.insertAIChatMessages(ctx, tx, chat.ID, messages)
	})
	if err != nil {
		return nil, err
	}
	return &chat, nil
}

// AppendAIChatMessages adds messages and moves the chat to the top of its owner's list.
func (u *DB) AppendAIChatMessages(ctx context.Context, chatID string, messages []*domain.AIChatMessage) error {
	return u.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.NewUpdate().Model((*domain.AIChat)(nil)).
			Set("updated_at = ?", time.Now()).Where("id = ?", chatID).Exec(ctx)
		if err != nil {
			return fmt.Errorf("ai chat not updated: %w", err)
		}
		// The chat may have been deleted while the tutor was replying.
		if n, _ := res.RowsAffected(); n == 0 {
			return domain.ErrAIChatNotFound
		}
		return u.insertAIChatMessages(ctx, tx, chatID, messages)
	})
}

// GetAIChat returns ErrAIChatNotFound for another user's chat too.
func (u *DB) GetAIChat(ctx context.Context, userID, id string) (*domain.AIChat, error) {
	chat := new(domain.AIChat)
	err := u.db.NewSelect().Model(chat).Where("ac.id = ?", id).Where("ac.user_id = ?", userID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrAIChatNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("ai chat query failed: %w", err)
	}
	return chat, nil
}

func (u *DB) ListAIChats(ctx context.Context, userID string, limit int) ([]*domain.AIChat, error) {
	chats := []*domain.AIChat{}
	err := u.db.NewSelect().Model(&chats).Where("ac.user_id = ?", userID).
		Order("ac.updated_at DESC").Limit(limit).Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("ai chats query failed: %w", err)
	}
	return chats, nil
}

// ListAIChatMessages returns the latest messages of a chat, oldest first.
func (u *DB) ListAIChatMessages(ctx context.Context, chatID string, limit int) ([]*domain.AIChatMessage, error) {
	messages := []*domain.AIChatMessage{}
	err := u.db.NewSelect().Model(&messages).Where("acm.chat_id = ?", chatID).
		Order("acm.created_at DESC", "acm.id DESC").Limit(limit).Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("ai chat messages query failed: %w", err)
	}
	slices.Reverse(messages)
	return messages, nil
}

// DeleteAIChat removes a chat; its messages go with it through the foreign key.
func (u *DB) DeleteAIChat(ctx context.Context, userID, id string) error {
	res, err := u.db.NewDelete().Model((*domain.AIChat)(nil)).
		Where("id = ?", id).Where("user_id = ?", userID).Exec(ctx)
	if err != nil {
		return fmt.Errorf("ai chat not deleted: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrAIChatNotFound
	}
	return nil
}
