// Package blog exercises the blog post flow (service, repository and public
// handlers) against a real Postgres and Redis.
//
//	BLOG_TEST_DSN=postgres://… BLOG_TEST_REDIS=localhost:6379 go test ./internal/tests/blog
//
// The database is migrated for the test, so point it at a disposable one.
package blog

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"

	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/cache"
	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/handler"
	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/repository"
	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/snowflake"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/services"
	"github.com/vkhangstack/hexagonal-architecture/internal/utils"
)

type env struct {
	db     *bun.DB
	cache  *cache.RedisCache
	svc    *services.BlogPostService
	feeds  *services.TextFeedService
	social *services.SocialPostService
	router *gin.Engine
	tagIDs []string
}

func setup(t *testing.T) *env {
	t.Helper()
	dsn, redisAddr := os.Getenv("BLOG_TEST_DSN"), os.Getenv("BLOG_TEST_REDIS")
	if dsn == "" || redisAddr == "" {
		t.Skip("BLOG_TEST_DSN and BLOG_TEST_REDIS are not set")
	}
	ctx := context.Background()
	db := bun.NewDB(sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn))), pgdialect.New())
	t.Cleanup(func() { _ = db.Close() })

	schema, err := os.ReadFile("../../migrations/20260623000001_cms_schema.up.sql")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, string(schema))
	require.NoError(t, err)
	schema, err = os.ReadFile("../../migrations/20261231000001_text_feed.up.sql")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, string(schema))
	require.NoError(t, err)
	schema, err = os.ReadFile("../../migrations/20270101000001_social_post.up.sql")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, string(schema))
	require.NoError(t, err)
	_, err = db.NewCreateTable().Model((*domain.Tag)(nil)).IfNotExists().Exec(ctx)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "TRUNCATE blog_posts, blog_post_tags, tags, text_feeds, social_posts")
	require.NoError(t, err)

	redisCache, err := cache.NewRedisCache(redisAddr, "")
	require.NoError(t, err)
	repo := repository.NewDB(db, redisCache, nil, snowflake.NewNode(1))
	svc := services.NewBlogPostService(repo)

	tagType := domain.TagType("post")
	var tagIDs []string
	for _, name := range []string{"Go", "React"} {
		tag, err := repo.CreateTag(ctx, domain.Tag{Name: name, Slug: "tag-" + name, Type: &tagType})
		require.NoError(t, err)
		tagIDs = append(tagIDs, tag.ID)
	}

	gin.SetMode(gin.TestMode)
	h := handler.NewBlogHandler(nil, svc, nil)
	router := gin.New()
	router.GET("/v1/blog/posts", h.ListPublishedPosts)
	router.GET("/v1/blog/posts/:slug", h.GetPostBySlug)
	feeds := services.NewTextFeedService(repo)
	router.GET("/v1/blog/text-feeds", handler.NewTextFeedHandler(feeds).ListPublished)
	social := services.NewSocialPostService(repo)
	socialHandler := handler.NewSocialPostHandler(social)
	router.GET("/v1/blog/social-posts", socialHandler.ListPublished)
	router.GET("/v1/blog/social-posts/:slug", socialHandler.GetPublished)
	return &env{db: db, cache: redisCache, svc: svc, feeds: feeds, social: social, router: router, tagIDs: tagIDs}
}

func (e *env) get(t *testing.T, path string, data any) int {
	t.Helper()
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	body := struct {
		Error int             `json:"error"`
		Data  json.RawMessage `json:"data"`
	}{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	if body.Error == 0 && data != nil {
		require.NoError(t, json.Unmarshal(body.Data, data))
	}
	return body.Error
}

func (e *env) create(t *testing.T, slug string, status domain.PostStatus) *domain.BlogPost {
	t.Helper()
	// TRUNCATE does not reach Redis: drop what an earlier run cached for this slug.
	require.NoError(t, e.cache.Delete(utils.CacheKeyPostPrefix+slug))
	post, err := e.svc.CreatePost(context.Background(), "1", domain.CreateBlogPostRequest{
		Title: slug, Slug: slug, Content: "<p>" + slug + "</p>", Status: status, TagIDs: e.tagIDs,
	})
	require.NoError(t, err)
	return post
}

func TestPublicPostIncludesTagsAndDates(t *testing.T) {
	e := setup(t)
	created := e.create(t, "public-post", domain.PostStatusPublished)
	require.Equal(t, e.tagIDs, created.TagIDs)

	// Read twice: the second response comes from the cache.
	for range 2 {
		var got domain.BlogPostBySlugResponse
		require.Zero(t, e.get(t, "/v1/blog/posts/public-post", &got))
		require.Equal(t, "<p>public-post</p>", got.Content)
		require.Len(t, got.Tags, 2)
		require.NotNil(t, got.PublishedAt)
	}
}

func TestDraftsAndRestrictedPostsStayPrivate(t *testing.T) {
	e := setup(t)
	e.create(t, "draft-post", domain.PostStatusDraft)
	e.create(t, "visible-post", domain.PostStatusPublished)
	hidden := e.create(t, "members-post", domain.PostStatusPublished)
	_, err := e.db.NewUpdate().Table("blog_posts").Set("visibility = 'members'").Where("id = ?", hidden.ID).Exec(context.Background())
	require.NoError(t, err)

	require.Equal(t, domain.ErrorCodeBlogPostNotFound, e.get(t, "/v1/blog/posts/draft-post", nil))
	require.Equal(t, domain.ErrorCodeBlogPostNotFound, e.get(t, "/v1/blog/posts/members-post", nil))
	require.Equal(t, domain.ErrorCodeBlogPostNotFound, e.get(t, "/v1/blog/posts/missing", nil))

	var list domain.BlogPostListResponse
	require.Zero(t, e.get(t, "/v1/blog/posts?status=draft", &list))
	require.Equal(t, 1, list.Total)
	require.Equal(t, "visible-post", list.Posts[0].Slug)
	require.Len(t, list.Posts[0].Tags, 2)
}

func TestUpdateInvalidatesCacheAndKeepsPublishDate(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	post := e.create(t, "old-slug", domain.PostStatusDraft)
	require.Nil(t, post.PublishedAt)

	published, slug := domain.PostStatusPublished, "new-slug"
	require.NoError(t, e.svc.UpdatePost(ctx, post.ID, domain.UpdateBlogPostRequest{Status: &published}))
	require.Zero(t, e.get(t, "/v1/blog/posts/old-slug", nil))
	first, err := e.svc.GetPost(ctx, post.ID)
	require.NoError(t, err)
	require.NotNil(t, first.PublishedAt)

	require.NoError(t, e.svc.UpdatePost(ctx, post.ID, domain.UpdateBlogPostRequest{Slug: &slug}))
	require.Equal(t, domain.ErrorCodeBlogPostNotFound, e.get(t, "/v1/blog/posts/old-slug", nil))
	require.Zero(t, e.get(t, "/v1/blog/posts/new-slug", nil))
	second, err := e.svc.GetPost(ctx, post.ID)
	require.NoError(t, err)
	require.True(t, first.PublishedAt.Equal(*second.PublishedAt))
	require.Len(t, second.Tags, 2, "an update without tag_ids must keep the tags")

	chosen := time.Date(2025, 1, 2, 3, 4, 0, 0, time.UTC)
	require.NoError(t, e.svc.UpdatePost(ctx, post.ID, domain.UpdateBlogPostRequest{PublishedAt: &chosen}))
	third, err := e.svc.GetPost(ctx, post.ID)
	require.NoError(t, err)
	require.True(t, chosen.Equal(*third.PublishedAt))
}

func TestDeletedPostDisappearsFromPublicEndpoint(t *testing.T) {
	e := setup(t)
	post := e.create(t, "doomed", domain.PostStatusPublished)
	require.Zero(t, e.get(t, "/v1/blog/posts/doomed", nil))
	require.NoError(t, e.svc.DeletePost(context.Background(), post.ID))
	require.Equal(t, domain.ErrorCodeBlogPostNotFound, e.get(t, "/v1/blog/posts/doomed", nil))
}
