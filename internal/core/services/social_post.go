package services

import (
	"context"
	"time"

	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/ports"
)

type SocialPostService struct {
	repo ports.SocialPostRepository
}

func NewSocialPostService(repo ports.SocialPostRepository) *SocialPostService {
	return &SocialPostService{repo: repo}
}

func (s *SocialPostService) Create(ctx context.Context, userID string, req domain.SaveSocialPostRequest) (*domain.SocialPost, error) {
	post := domain.SocialPost{CreatedBy: userID}
	applySocialPost(&post, req)
	return s.repo.CreateSocialPost(ctx, post)
}

func (s *SocialPostService) Update(ctx context.Context, userID, id string, req domain.SaveSocialPostRequest) (*domain.SocialPost, error) {
	post, err := s.repo.GetSocialPost(ctx, id)
	if err != nil {
		return nil, err
	}
	applySocialPost(post, req)
	post.UpdatedAt = time.Now()
	post.UpdatedBy = &userID
	if err := s.repo.UpdateSocialPost(ctx, *post); err != nil {
		return nil, err
	}
	return post, nil
}

func (s *SocialPostService) Delete(ctx context.Context, id string) error {
	return s.repo.DeleteSocialPost(ctx, id)
}

func (s *SocialPostService) List(ctx context.Context, filter domain.SocialPostFilter) ([]*domain.SocialPost, int, error) {
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 20
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	return s.repo.ListSocialPosts(ctx, filter)
}

// ListPublished returns only visible posts, each with its public version.
func (s *SocialPostService) ListPublished(ctx context.Context, filter domain.SocialPostFilter) ([]domain.PublicSocialPost, int, error) {
	filter.PublishedOnly = true
	posts, total, err := s.List(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	result := make([]domain.PublicSocialPost, 0, len(posts))
	for _, post := range posts {
		result = append(result, toPublicSocialPost(post))
	}
	return result, total, nil
}

func (s *SocialPostService) GetPublished(ctx context.Context, slug string) (*domain.PublicSocialPost, error) {
	post, err := s.repo.GetPublishedSocialPostBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	public := toPublicSocialPost(post)
	return &public, nil
}

func applySocialPost(post *domain.SocialPost, req domain.SaveSocialPostRequest) {
	post.Title = req.Title
	post.Slug = req.Slug
	post.FacebookContent = req.FacebookContent
	post.LinkedInContent = req.LinkedInContent
	post.PublicVersion = req.PublicVersion
	post.PublishedAt = feedPublishedAt(req.Published, post.PublishedAt)
}

// toPublicSocialPost expects a published post.
func toPublicSocialPost(post *domain.SocialPost) domain.PublicSocialPost {
	content := post.FacebookContent
	if post.PublicVersion == domain.SocialVersionLinkedIn {
		content = post.LinkedInContent
	}
	return domain.PublicSocialPost{
		ID: post.ID, Title: post.Title, Slug: post.Slug, Content: content, PublishedAt: *post.PublishedAt,
	}
}
