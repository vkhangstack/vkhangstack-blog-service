// Command seed_posts fills the blog with sample categories, tags and posts.
//
//	go run ./scripts/seed_posts             create what is missing (safe to re-run)
//	go run ./scripts/seed_posts -clean      delete the seeded posts, then exit
//	go run ./scripts/seed_posts -author ID  own the posts with this account
//
// It reads the same .env as the server and expects migrations to have run.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"

	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/cache"
	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/repository"
	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/snowflake"
	"github.com/vkhangstack/hexagonal-architecture/internal/config"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/services"
	"github.com/vkhangstack/hexagonal-architecture/internal/utils"
)

// Differs from the server's NODE_ID so both can generate IDs at the same time.
const snowflakeNodeID = 1023

type seeder struct {
	db     *bun.DB
	cache  *cache.RedisCache
	repo   *repository.DB
	posts  *services.BlogPostService
	author string
}

func main() {
	clean := flag.Bool("clean", false, "delete the seeded posts and exit")
	author := flag.String("author", "", "account ID that owns the data (default: the oldest account)")
	allowRemote := flag.Bool("allow-remote", false, "allow a database that is not on this machine")
	flag.Parse()

	_ = godotenv.Load()
	cfg := config.LoadConfig()
	if !*allowRemote && !isLocal(cfg.DB.Host) {
		log.Fatalf("DB_HOST is %q, not a local database; pass -allow-remote if you really mean it", cfg.DB.Host)
	}
	if err := run(context.Background(), cfg, *author, *clean); err != nil {
		log.Fatal(err)
	}
}

func isLocal(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}

func run(ctx context.Context, cfg config.Config, author string, clean bool) error {
	dsn := url.URL{
		Scheme: "postgres", User: url.UserPassword(cfg.DB.User, cfg.DB.Password),
		Host: net.JoinHostPort(cfg.DB.Host, cfg.DB.Port), Path: cfg.DB.DBName,
		RawQuery: "sslmode=" + cfg.DB.SSLMode,
	}
	db := bun.NewDB(sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn.String()))), pgdialect.New())
	defer db.Close()

	redisCache, err := cache.NewRedisCache(cfg.Cache.Host, cfg.Cache.Password)
	if err != nil {
		return err
	}
	repo := repository.NewDB(db, redisCache, nil, snowflake.NewNode(snowflakeNodeID))
	s := &seeder{db: db, cache: redisCache, repo: repo, posts: services.NewBlogPostService(repo), author: author}

	fmt.Printf("database: %s on %s\n", cfg.DB.DBName, dsn.Host)
	if clean {
		return s.clean(ctx)
	}
	return s.seed(ctx)
}

func (s *seeder) seed(ctx context.Context) error {
	if err := s.resolveAuthor(ctx); err != nil {
		return err
	}

	categoryIDs := map[string]string{}
	for _, c := range seedCategories {
		id, err := s.findOrCreate(ctx, "category", "blog_categories", c, func() (string, error) {
			created, err := s.repo.CreateCategory(ctx, domain.BlogCategory{
				Name: c.name, Slug: c.slug, IsActive: true, CreatedBy: &s.author,
			})
			if err != nil {
				return "", err
			}
			return created.ID, nil
		})
		if err != nil {
			return err
		}
		categoryIDs[c.slug] = id
	}

	tagIDs := map[string]string{}
	tagType := domain.TagTypePost
	for _, t := range seedTags {
		id, err := s.findOrCreate(ctx, "tag", "tags", t, func() (string, error) {
			created, err := s.repo.CreateTag(ctx, domain.Tag{
				Name: t.name, Slug: t.slug, Type: &tagType, AuthorID: &s.author,
			})
			if err != nil {
				return "", err
			}
			return created.ID, nil
		})
		if err != nil {
			return err
		}
		tagIDs[t.slug] = id
	}

	for _, p := range seedPosts {
		_, err := s.findOrCreate(ctx, "post", "blog_posts", named{slugPrefix + p.file, p.title}, func() (string, error) {
			return s.createPost(ctx, p, categoryIDs, tagIDs)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) createPost(ctx context.Context, p seedPost, categoryIDs, tagIDs map[string]string) (string, error) {
	html, err := contentFS.ReadFile("content/" + p.file + ".html")
	if err != nil {
		return "", err
	}
	category := categoryIDs[p.category]
	req := domain.CreateBlogPostRequest{
		Title:      p.title,
		Slug:       slugPrefix + p.file,
		Content:    strings.TrimSpace(string(html)),
		CategoryID: &category,
		Status:     p.status,
	}
	if p.excerpt != "" {
		req.Excerpt = &p.excerpt
	}
	if p.cover != "" {
		req.CoverImageURL = &p.cover
	}
	for _, tag := range p.tags {
		req.TagIDs = append(req.TagIDs, tagIDs[tag])
	}
	if p.status == domain.PostStatusPublished {
		publishedAt := time.Now().AddDate(0, 0, -p.daysAgo)
		req.PublishedAt = &publishedAt
	}
	post, err := s.posts.CreatePost(ctx, s.author, req)
	if err != nil {
		return "", err
	}
	return post.ID, nil
}

// findOrCreate reuses the row with the same slug, soft-deleted rows included
// because the unique index covers them too.
func (s *seeder) findOrCreate(ctx context.Context, kind, table string, item named, create func() (string, error)) (string, error) {
	var id string
	err := s.db.NewSelect().Table(table).Column("id").Where("slug = ?", item.slug).Scan(ctx, &id)
	if err == nil {
		fmt.Printf("  exists   %-8s %s\n", kind, item.slug)
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("look up %s %s: %w", kind, item.slug, err)
	}
	if id, err = create(); err != nil {
		return "", fmt.Errorf("create %s %s: %w", kind, item.slug, err)
	}
	fmt.Printf("  created  %-8s %s\n", kind, item.slug)
	return id, nil
}

// resolveAuthor picks the oldest account by default. The CMS lists only the tags
// owned by the signed-in account, so the author matters.
func (s *seeder) resolveAuthor(ctx context.Context) error {
	query := s.db.NewSelect().Table("accounts").ColumnExpr("id::text, username").Where("deleted_at IS NULL")
	if s.author != "" {
		query = query.Where("id::text = ?", s.author)
	}
	var username string
	err := query.OrderExpr("created_at ASC").Limit(1).Scan(ctx, &s.author, &username)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("no matching account; create one first or check -author")
	}
	if err != nil {
		return fmt.Errorf("look up author: %w", err)
	}
	fmt.Printf("author:   %s (%s)\n", username, s.author)
	return nil
}

// clean permanently removes the seeded posts. Tags and categories stay, since
// real posts may be using them by now.
func (s *seeder) clean(ctx context.Context) error {
	slugs := make([]string, len(seedPosts))
	for i, p := range seedPosts {
		slugs[i] = slugPrefix + p.file
	}
	var ids []string
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		err := tx.NewSelect().Table("blog_posts").Column("id").Where("slug IN (?)", bun.In(slugs)).Scan(ctx, &ids)
		if err != nil || len(ids) == 0 {
			return err
		}
		if _, err := tx.NewDelete().Table("blog_post_tags").Where("post_id IN (?)", bun.In(ids)).Exec(ctx); err != nil {
			return err
		}
		_, err = tx.NewDelete().Table("blog_posts").Where("id IN (?)", bun.In(ids)).Exec(ctx)
		return err
	})
	if err != nil {
		return fmt.Errorf("delete seeded posts: %w", err)
	}
	for _, key := range append(slugs, ids...) {
		if err := s.cache.Delete(utils.CacheKeyPostPrefix + key); err != nil {
			return err
		}
	}
	fmt.Printf("deleted %d seeded post(s)\n", len(ids))
	return nil
}
