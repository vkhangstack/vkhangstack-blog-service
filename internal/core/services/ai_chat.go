package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/ports"
	"github.com/vkhangstack/hexagonal-architecture/internal/logger"
)

const (
	aiChatListLimit    = 100
	aiChatMessageLimit = 200
	// aiChatHistoryLimit caps what each reply costs. Keep it even: messages are stored in
	// user/assistant pairs and the history sent to the model must start with the user.
	aiChatHistoryLimit = 40
	aiChatTitleLength  = 60
	aiChatReplyTimeout = 90 * time.Second
)

// AIChatService runs English-practice chats between a user and the AI tutor.
type AIChatService struct {
	repo    ports.AIChatRepository
	tutor   ports.EnglishTutor
	limiter *RateLimiter
}

// NewAIChatService accepts a nil tutor, which leaves past chats readable but disables sending.
func NewAIChatService(repo ports.AIChatRepository, tutor ports.EnglishTutor, limiter *RateLimiter) *AIChatService {
	return &AIChatService{repo: repo, tutor: tutor, limiter: limiter}
}

func (s *AIChatService) ListChats(ctx context.Context, userID string) ([]*domain.AIChat, error) {
	return s.repo.ListAIChats(ctx, userID, aiChatListLimit)
}

func (s *AIChatService) GetChat(ctx context.Context, userID, chatID string) (*domain.AIChatWithMessages, error) {
	chat, err := s.repo.GetAIChat(ctx, userID, chatID)
	if err != nil {
		return nil, err
	}
	messages, err := s.repo.ListAIChatMessages(ctx, chat.ID, aiChatMessageLimit)
	if err != nil {
		return nil, err
	}
	return &domain.AIChatWithMessages{Chat: chat, Messages: messages}, nil
}

func (s *AIChatService) DeleteChat(ctx context.Context, userID, chatID string) error {
	return s.repo.DeleteAIChat(ctx, userID, chatID)
}

// StartChat gets a reply to the first message, then saves the chat with both messages.
func (s *AIChatService) StartChat(ctx context.Context, userID string, req domain.StartAIChatRequest) (*domain.AIChatWithMessages, error) {
	chat := domain.AIChat{UserID: userID, Mode: req.Mode, Level: req.Level, Title: aiChatTitle(req.Content)}
	messages, err := s.exchange(ctx, chat, nil, req.Content)
	if err != nil {
		return nil, err
	}
	created, err := s.repo.CreateAIChat(ctx, chat, messages)
	if err != nil {
		return nil, err
	}
	return &domain.AIChatWithMessages{Chat: created, Messages: messages}, nil
}

// SendMessage returns only the two new messages.
func (s *AIChatService) SendMessage(ctx context.Context, userID, chatID, content string) (*domain.AIChatWithMessages, error) {
	chat, err := s.repo.GetAIChat(ctx, userID, chatID)
	if err != nil {
		return nil, err
	}
	history, err := s.repo.ListAIChatMessages(ctx, chat.ID, aiChatHistoryLimit)
	if err != nil {
		return nil, err
	}
	messages, err := s.exchange(ctx, *chat, history, content)
	if err != nil {
		return nil, err
	}
	if err := s.repo.AppendAIChatMessages(ctx, chat.ID, messages); err != nil {
		return nil, err
	}
	return &domain.AIChatWithMessages{Chat: chat, Messages: messages}, nil
}

// exchange asks the tutor for a reply and returns the unsaved user/assistant pair. Nothing is
// stored when the tutor fails, so the user can simply send the message again.
func (s *AIChatService) exchange(ctx context.Context, chat domain.AIChat, history []*domain.AIChatMessage, content string) ([]*domain.AIChatMessage, error) {
	if s.tutor == nil {
		return nil, domain.ErrAINotConfigured
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, domain.ErrAIChatEmpty
	}
	if ok, _ := s.limiter.Allow(chat.UserID); !ok {
		return nil, domain.ErrAIChatRateLimited
	}

	question := &domain.AIChatMessage{Role: domain.AIChatRoleUser, Content: content}
	replyCtx, cancel := context.WithTimeout(ctx, aiChatReplyTimeout)
	defer cancel()
	reply, err := s.tutor.Reply(replyCtx, chat.Mode, chat.Level, append(history, question))
	if errors.Is(err, domain.ErrAIChatDeclined) {
		return nil, err
	}
	if err != nil {
		logger.Log.WithError(err).WithField("chat_id", chat.ID).Error("AIChatService: tutor failed to reply")
		return nil, domain.ErrAIChatUnavailable
	}

	// Explicit, distinct times: rows inserted in one transaction would share NOW().
	now := time.Now()
	question.CreatedAt = now
	return []*domain.AIChatMessage{question, {
		Role: domain.AIChatRoleAssistant, Content: reply, CreatedAt: now.Add(time.Millisecond),
	}}, nil
}

func aiChatTitle(content string) string {
	title := []rune(strings.Join(strings.Fields(content), " "))
	if len(title) > aiChatTitleLength {
		return strings.TrimSpace(string(title[:aiChatTitleLength])) + "…"
	}
	return string(title)
}
