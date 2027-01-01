package blog

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
)

func socialRequest(slug string) domain.SaveSocialPostRequest {
	return domain.SaveSocialPostRequest{
		Title: "Cache", Slug: slug, FacebookContent: "fb text", LinkedInContent: "li text",
		PublicVersion: domain.SocialVersionFacebook, Published: true,
	}
}

func TestSocialPostNormalize(t *testing.T) {
	tests := map[string]struct {
		change func(*domain.SaveSocialPostRequest)
		ok     bool
	}{
		"valid":                          {func(*domain.SaveSocialPostRequest) {}, true},
		"blank title":                    {func(r *domain.SaveSocialPostRequest) { r.Title = "  " }, false},
		"slug with a path":               {func(r *domain.SaveSocialPostRequest) { r.Slug = "a/b" }, false},
		"slug with outer hyphen":         {func(r *domain.SaveSocialPostRequest) { r.Slug = "a-" }, false},
		"published without its version":  {func(r *domain.SaveSocialPostRequest) { r.FacebookContent = " \n" }, false},
		"published, other version blank": {func(r *domain.SaveSocialPostRequest) { r.LinkedInContent = "" }, true},
		"blank draft": {func(r *domain.SaveSocialPostRequest) {
			r.FacebookContent, r.LinkedInContent, r.Published = "", "", false
		}, true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			req := socialRequest("cache-101")
			tt.change(&req)
			if err := req.Normalize(); tt.ok {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestSocialPostLifecycle(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	type list struct {
		Total int              `json:"total"`
		Posts []map[string]any `json:"posts"`
	}
	public := func() (got list) {
		require.Zero(t, e.get(t, "/v1/blog/social-posts", &got))
		return got
	}
	require.NotNil(t, public().Posts, "an empty list must be [], not null")

	post, err := e.social.Create(ctx, "1", socialRequest("cache"))
	require.NoError(t, err)
	draft := socialRequest("draft")
	draft.Published = false
	hidden, err := e.social.Create(ctx, "1", draft)
	require.NoError(t, err)

	// Only the chosen version and no author data reach the public.
	got := public()
	require.Equal(t, 1, got.Total)
	require.Equal(t, "fb text", got.Posts[0]["content"])
	for _, key := range []string{"facebook_content", "linkedin_content", "created_by"} {
		require.NotContains(t, got.Posts[0], key)
	}
	require.Equal(t, domain.ErrorCodeSocialPostNotFound, e.get(t, "/v1/blog/social-posts/draft", nil))
	_, total, err := e.social.List(ctx, domain.SocialPostFilter{})
	require.NoError(t, err)
	require.Equal(t, 2, total)

	// Switching the version keeps the publish date.
	req := socialRequest("cache")
	req.PublicVersion = domain.SocialVersionLinkedIn
	edited, err := e.social.Update(ctx, "2", post.ID, req)
	require.NoError(t, err)
	require.WithinDuration(t, *post.PublishedAt, *edited.PublishedAt, 1000)
	var one domain.PublicSocialPost
	require.Zero(t, e.get(t, "/v1/blog/social-posts/cache", &one))
	require.Equal(t, "li text", one.Content)

	_, err = e.social.Create(ctx, "1", socialRequest("cache"))
	require.ErrorIs(t, err, domain.ErrSocialPostSlugExists)
	_, err = e.social.Update(ctx, "1", hidden.ID, socialRequest("cache"))
	require.ErrorIs(t, err, domain.ErrSocialPostSlugExists)

	require.NoError(t, e.social.Delete(ctx, post.ID))
	require.Equal(t, domain.ErrorCodeSocialPostNotFound, e.get(t, "/v1/blog/social-posts/cache", nil))
	require.ErrorIs(t, e.social.Delete(ctx, post.ID), domain.ErrSocialPostNotFound)
}
