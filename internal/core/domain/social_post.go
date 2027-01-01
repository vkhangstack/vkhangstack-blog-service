package domain

import (
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/uptrace/bun"
)

var (
	// ErrSocialPostNotFound is returned when a social post does not exist or is not public.
	ErrSocialPostNotFound = errors.New("social post not found")
	// ErrSocialPostSlugExists is returned when another social post uses the slug.
	ErrSocialPostSlugExists = errors.New("slug is already used by another social post")
)

// SocialVersion names one of the versions written for a topic.
type SocialVersion string

const (
	SocialVersionFacebook SocialVersion = "facebook"
	SocialVersionLinkedIn SocialVersion = "linkedin"
)

// SocialPost is one topic with a plain-text version per social network. The
// versions are posted by hand; the blog shows the one named by PublicVersion.
type SocialPost struct {
	bun.BaseModel   `bun:"table:social_posts,alias:sp"`
	ID              string        `bun:"id,pk,type:varchar(20)" json:"id"`
	Title           string        `bun:"title,notnull,type:varchar(200)" json:"title"`
	Slug            string        `bun:"slug,notnull,unique,type:varchar(200)" json:"slug"`
	FacebookContent string        `bun:"facebook_content,notnull,type:text" json:"facebook_content"`
	LinkedInContent string        `bun:"linkedin_content,notnull,type:text" json:"linkedin_content"`
	PublicVersion   SocialVersion `bun:"public_version,notnull,type:varchar(20)" json:"public_version"`
	// PublishedAt is nil while the post is hidden from the public blog.
	PublishedAt *time.Time `bun:"published_at,nullzero,type:timestamptz" json:"published_at"`
	CreatedAt   time.Time  `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt   time.Time  `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
	CreatedBy   string     `bun:"created_by,notnull,type:varchar(20)" json:"created_by"`
	UpdatedBy   *string    `bun:"updated_by,nullzero,type:varchar(20)" json:"updated_by"`
}

// PublicSocialPost is what the public endpoints expose: only the chosen version.
type PublicSocialPost struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Slug        string    `json:"slug"`
	Content     string    `json:"content"`
	PublishedAt time.Time `json:"published_at"`
}

// SaveSocialPostRequest is the body for both creating and updating a social post.
type SaveSocialPostRequest struct {
	Title           string        `json:"title" binding:"required,max=200"`
	Slug            string        `json:"slug" binding:"required,max=200"`
	FacebookContent string        `json:"facebook_content" binding:"max=10000"`
	LinkedInContent string        `json:"linkedin_content" binding:"max=3000"` // LinkedIn's own limit
	PublicVersion   SocialVersion `json:"public_version" binding:"required,oneof=facebook linkedin"`
	Published       bool          `json:"published"`
}

var socialSlugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Normalize trims the text fields and checks the rules binding tags cannot
// express. A draft may leave either version empty.
func (r *SaveSocialPostRequest) Normalize() error {
	r.Title = strings.TrimSpace(r.Title)
	r.FacebookContent = strings.TrimSpace(r.FacebookContent)
	r.LinkedInContent = strings.TrimSpace(r.LinkedInContent)
	if r.Title == "" {
		return errors.New("title must not be blank")
	}
	if !socialSlugPattern.MatchString(r.Slug) {
		return errors.New("slug may only contain lowercase letters, digits and single hyphens")
	}
	content := r.FacebookContent
	if r.PublicVersion == SocialVersionLinkedIn {
		content = r.LinkedInContent
	}
	if r.Published && content == "" {
		return errors.New("the version shown on the blog must not be blank")
	}
	return nil
}

type SocialPostFilter struct {
	// PublishedOnly has no form tag, so clients cannot set it.
	PublishedOnly bool `form:"-"`
	Page          int  `form:"page"`
	Limit         int  `form:"limit"`
}
