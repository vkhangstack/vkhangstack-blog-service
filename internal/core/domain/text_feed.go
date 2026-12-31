package domain

import (
	"errors"
	"time"

	"github.com/uptrace/bun"
)

// ErrTextFeedNotFound is returned when a text feed entry does not exist.
var ErrTextFeedNotFound = errors.New("text feed not found")

// TextFeed is a short plain-text update shown in the blog's news sidebar.
type TextFeed struct {
	bun.BaseModel `bun:"table:text_feeds,alias:tf"`
	ID            string `bun:"id,pk,type:varchar(20)" json:"id"`
	Content       string `bun:"content,notnull,type:text" json:"content"`
	// PublishedAt is nil while the entry is hidden from the public blog.
	PublishedAt *time.Time `bun:"published_at,nullzero,type:timestamptz" json:"published_at"`
	CreatedAt   time.Time  `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt   time.Time  `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
	CreatedBy   string     `bun:"created_by,notnull,type:varchar(20)" json:"created_by"`
	UpdatedBy   *string    `bun:"updated_by,nullzero,type:varchar(20)" json:"updated_by"`
}

// PublicTextFeed is what the public endpoint exposes.
type PublicTextFeed struct {
	ID          string    `json:"id"`
	Content     string    `json:"content"`
	PublishedAt time.Time `json:"published_at"`
}

// SaveTextFeedRequest is the body for both creating and updating an entry.
type SaveTextFeedRequest struct {
	Content   string `json:"content" binding:"required,max=1000"`
	Published bool   `json:"published"`
}

type TextFeedFilter struct {
	// PublishedOnly has no form tag, so clients cannot set it.
	PublishedOnly bool `form:"-"`
	Page          int  `form:"page"`
	Limit         int  `form:"limit"`
}
