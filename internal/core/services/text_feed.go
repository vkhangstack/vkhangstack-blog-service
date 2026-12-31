package services

import (
	"context"
	"time"

	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/ports"
)

type TextFeedService struct {
	repo ports.TextFeedRepository
}

func NewTextFeedService(repo ports.TextFeedRepository) *TextFeedService {
	return &TextFeedService{repo: repo}
}

func (s *TextFeedService) Create(ctx context.Context, userID string, req domain.SaveTextFeedRequest) (*domain.TextFeed, error) {
	return s.repo.CreateTextFeed(ctx, domain.TextFeed{
		Content:     req.Content,
		PublishedAt: feedPublishedAt(req.Published, nil),
		CreatedBy:   userID,
	})
}

func (s *TextFeedService) Update(ctx context.Context, userID, id string, req domain.SaveTextFeedRequest) (*domain.TextFeed, error) {
	feed, err := s.repo.GetTextFeed(ctx, id)
	if err != nil {
		return nil, err
	}
	feed.Content = req.Content
	feed.PublishedAt = feedPublishedAt(req.Published, feed.PublishedAt)
	feed.UpdatedAt = time.Now()
	feed.UpdatedBy = &userID
	if err := s.repo.UpdateTextFeed(ctx, *feed); err != nil {
		return nil, err
	}
	return feed, nil
}

func (s *TextFeedService) Delete(ctx context.Context, id string) error {
	return s.repo.DeleteTextFeed(ctx, id)
}

func (s *TextFeedService) List(ctx context.Context, filter domain.TextFeedFilter) ([]*domain.TextFeed, int, error) {
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 20
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	return s.repo.ListTextFeeds(ctx, filter)
}

// ListPublished returns only visible entries, without who wrote them.
func (s *TextFeedService) ListPublished(ctx context.Context, filter domain.TextFeedFilter) ([]domain.PublicTextFeed, int, error) {
	filter.PublishedOnly = true
	feeds, total, err := s.List(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	result := make([]domain.PublicTextFeed, 0, len(feeds))
	for _, feed := range feeds {
		result = append(result, domain.PublicTextFeed{ID: feed.ID, Content: feed.Content, PublishedAt: *feed.PublishedAt})
	}
	return result, total, nil
}

// feedPublishedAt keeps the original date while an entry stays published, so
// fixing a typo does not move it back to the top.
func feedPublishedAt(published bool, existing *time.Time) *time.Time {
	if !published {
		return nil
	}
	if existing != nil {
		return existing
	}
	now := time.Now()
	return &now
}
