package domain

import (
	"context"
	"time"

	"github.com/uptrace/bun"
)

type JSONB []byte
type JSON map[string]any

type Message struct {
	bun.BaseModel `bun:"table:messages"`
	ID            string `bun:"id,pk"          json:"id"`
	UserID        string `bun:"user_id,notnull" json:"user_id"`
	Body          string `bun:"body,notnull"    json:"body"`
}

type Base struct {
	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	DeletedAt time.Time `bun:",soft_delete,nullzero"`
}

func (b *Base) BeforeInsert(_ context.Context, _ *bun.InsertQuery) error {
	now := time.Now()
	if b.CreatedAt.IsZero() {
		b.CreatedAt = now
	}
	b.UpdatedAt = now
	return nil
}

func (b *Base) BeforeUpdate(_ context.Context, _ *bun.UpdateQuery) error {
	b.UpdatedAt = time.Now()
	return nil
}

type Account struct {
	bun.BaseModel       `bun:"table:accounts"`
	ID                  string     `bun:"id,pk"`
	FirstName           string     `bun:"first_name,notnull"`
	LastName            string     `bun:"last_name,notnull"`
	Username            string     `bun:"username,notnull"`
	Password            string     `bun:"password,notnull"`
	Email               *string    `bun:"email"`
	PhoneNumber         *string    `bun:"phone_number"`
	FullName            string     `bun:"full_name,notnull"`
	Role                string     `bun:"role,notnull"`
	Status              string     `bun:"status,notnull,default:'active'"`
	IsActive            bool       `bun:"is_active,notnull,default:false"`
	LastLogin           *time.Time `bun:"last_login"`
	BlockedAt           *time.Time `bun:"blocked_at"`
	FailedLoginAttempts int        `bun:"failed_login_attempts,notnull,default:0"`
	CreatedAt           time.Time  `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt           time.Time  `bun:",nullzero,notnull,default:current_timestamp"`
	DeletedAt           time.Time  `bun:",soft_delete,nullzero"`
}

type Store struct {
	bun.BaseModel `bun:"table:stores"`
	ID            uint64    `bun:"id,pk"`
	Name          string    `bun:"name,notnull"`
	Description   string    `bun:"description"`
	Address       string    `bun:"address,notnull"`
	ImageURL      string    `bun:"image_url"`
	Phone         string    `bun:"phone,notnull"`
	Email         string    `bun:"email"`
	IsActive      bool      `bun:"is_active,notnull"`
	CreatedAt     time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt     time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	DeletedAt     time.Time `bun:",soft_delete,nullzero"`
}

type Customer struct {
	bun.BaseModel `bun:"table:customers"`
	ID            uint64    `bun:"id,pk"`
	Email         string    `bun:"email,notnull"`
	ExternalID    string    `bun:"external_id"`
	Password      string    `bun:"password"`
	IsActive      bool      `bun:"is_active,notnull"`
	Balance       float64   `bun:"balance"`
	CreatedAt     time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt     time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	DeletedAt     time.Time `bun:",soft_delete,nullzero"`
}

type Category struct {
	bun.BaseModel `bun:"table:categories"`
	ID            uint64                 `bun:"id,pk"`
	Name          string                 `bun:"name,notnull"`
	Description   string                 `bun:"description,notnull"`
	ImageURL      string                 `bun:"image_url,notnull"`
	IsActive      bool                   `bun:"is_active,notnull"`
	Subcategories map[string]interface{} `bun:"subcategories,type:jsonb"` // PostgreSQL JSONB
	CreatedAt     time.Time              `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt     time.Time              `bun:",nullzero,notnull,default:current_timestamp"`
	DeletedAt     time.Time              `bun:",soft_delete,nullzero"`
}

type Product struct {
	bun.BaseModel `bun:"table:products"`
	ID            uint64    `bun:"id,pk"`
	Name          string    `bun:"name,notnull"`
	Description   string    `bun:"description,notnull"`
	CostPrice     float64   `bun:"cost_price,notnull"`
	SalePrice     float64   `bun:"sale_price"`
	IsActive      bool      `bun:"is_active,notnull"`
	ImageURL      string    `bun:"image_url"`
	CategoryID    uint64    `bun:"category_id,notnull"`
	CreatedAt     time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt     time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	DeletedAt     time.Time `bun:",soft_delete,nullzero"`
}

type Staff struct {
	bun.BaseModel    `bun:"table:staff"`
	ID               uint64    `bun:"id,pk"`
	FullName         string    `bun:"full_name,notnull"`
	StoreID          uint64    `bun:"store_id,notnull"`
	Role             string    `bun:"role,notnull"`
	Email            string    `bun:"email"`
	AuthenticationID string    `bun:"authentication_id,notnull"`
	IsActive         bool      `bun:"is_active,notnull"`
	CreatedAt        time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt        time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	DeletedAt        time.Time `bun:",soft_delete,nullzero"`
}

type Order struct {
	bun.BaseModel `bun:"table:orders"`
	ID            uint64    `bun:"id,pk"`
	CustomerID    uint64    `bun:"customer_id,notnull"`
	StoreID       uint64    `bun:"store_id,notnull"`
	TotalPrice    float64   `bun:"total_price,notnull"`
	Status        string    `bun:"status,notnull"`
	CreatedAt     time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt     time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	DeletedAt     time.Time `bun:",soft_delete,nullzero"`
}

type OrderItem struct {
	bun.BaseModel `bun:"table:order_items"`
	ID            uint64    `bun:"id,pk"`
	OrderID       uint64    `bun:"order_id,notnull"`
	ProductID     uint64    `bun:"product_id,notnull"`
	Quantity      int       `bun:"quantity,notnull"`
	UnitPrice     float64   `bun:"unit_price,notnull"`
	CreatedAt     time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt     time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	DeletedAt     time.Time `bun:",soft_delete,nullzero"`
}

type Inventory struct {
	bun.BaseModel `bun:"table:inventories"`
	ID            uint64    `bun:"id,pk"`
	ProductID     uint64    `bun:"product_id,notnull"`
	StoreID       uint64    `bun:"store_id,notnull"`
	Quantity      int       `bun:"quantity,notnull"`
	ReorderLevel  int       `bun:"reorder_level,notnull"`
	CreatedAt     time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt     time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	DeletedAt     time.Time `bun:",soft_delete,nullzero"`
}

type Payment struct {
	bun.BaseModel `bun:"table:payments"`
	ID            uint64    `bun:"id,pk"`
	CustomerID    uint64    `bun:"customer_id,notnull"`
	BuyerInfo     *Customer `bun:"rel:belongs-to,join:customer_id=id"`
	CheckoutID    string    `bun:"checkout_id,notnull"`
	OrderID       uint64    `bun:"order_id,notnull"`
}

type OrderInfo struct {
	bun.BaseModel `bun:"table:order_infos"`
	ID            uint64 `bun:"id,pk"`
	OrderID       uint64 `bun:"order_id"`
	SellerAccount string `bun:"seller_account"`
	Amount        string `bun:"amount"`
	Currency      string `bun:"currency"`
	Status        string `bun:"status"`
}

type JtiSession struct {
	bun.BaseModel `bun:"table:jti_sessions"`
	ID            uint64     `bun:"id,pk"`
	UserID        string     `bun:"user_id,notnull"`
	Jti           string     `bun:"jti,notnull"`
	IsRevoked     bool       `bun:"is_revoked,notnull,default:false"`
	CreatedAt     time.Time  `bun:"created_at,notnull,default:current_timestamp"`
	ExpiresAt     *time.Time `bun:"expires_at"`
}

type FirebaseInfo struct {
	bun.BaseModel `bun:"table:firebase_infos"`
	ClientID      string `bun:"client_id"`
	PrivateID     string `bun:"private_id"`
}

type Tag struct {
	bun.BaseModel `bun:"table:tags,alias:t"`
	ID            string    `bun:"id,pk,type:varchar(20)"              json:"id"`
	Name          string    `bun:"name,notnull,type:varchar(100)" json:"name"`
	Slug          string    `bun:"slug,notnull,type:varchar(100)" json:"slug"`
	Type          *TagType  `bun:"type,notnull,type:varchar(50)"  json:"type"`
	AuthorID      *string   `bun:"author_id,nullzero,type:varchar(20)" json:"author_id"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt     time.Time `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
}

type BlogPostTag struct {
	bun.BaseModel `bun:"table:blog_post_tags"`
	PostID        string `bun:"post_id,pk,type:varchar(20)"`
	TagID         string `bun:"tag_id,pk,type:varchar(20)"`
}

type BlogCategory struct {
	bun.BaseModel `bun:"table:blog_categories,alias:bc"`
	ID            string    `bun:"id,pk,type:varchar(20)"                              json:"id"`
	Name          string    `bun:"name,notnull,type:varchar(255)"                 json:"name"`
	Slug          string    `bun:"slug,notnull,type:varchar(255)"                 json:"slug"`
	Description   *string   `bun:"description,nullzero,type:text"                 json:"description"`
	ParentID      *string   `bun:"parent_id,nullzero,type:varchar(20)"                 json:"parent_id"`
	IsActive      bool      `bun:"is_active,notnull,default:true,type:boolean"    json:"is_active"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt     time.Time `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
	DeletedAt     time.Time `bun:"deleted_at,soft_delete,nullzero,type:timestamptz"                       json:"-"`
	CreatedBy     *string   `bun:"created_by,nullzero,type:varchar(20)"                 json:"created_by"`
	UpdatedBy     *string   `bun:"updated_by,nullzero,type:varchar(20)"                 json:"updated_by"`
	DeletedBy     *string   `bun:"deleted_by,nullzero,type:varchar(20)"                 json:"deleted_by"`
}

type BlogPost struct {
	bun.BaseModel `bun:"table:blog_posts,alias:bp"`
	ID            string         `bun:"id,pk,type:varchar(20)"                               json:"id"`
	Title         string         `bun:"title,notnull,type:varchar(500)"                 json:"title"`
	Slug          string         `bun:"slug,notnull,type:varchar(500)"                  json:"slug"`
	Excerpt       *string        `bun:"excerpt,nullzero,type:text"                      json:"excerpt"`
	Content       string         `bun:"content,notnull,type:text"                       json:"content"`
	CoverImageURL *string        `bun:"cover_image_url,nullzero,type:varchar(1000)"     json:"cover_image_url"`
	CategoryID    *string        `bun:"category_id,nullzero,type:varchar(20)"                json:"category_id"`
	Status        PostStatus     `bun:"status,notnull,default:'draft',type:varchar(50)" json:"status"`
	PublishedAt   *time.Time     `bun:"published_at,nullzero,type:timestamptz"          json:"published_at"`
	ScheduledAt   *time.Time     `bun:"scheduled_at,nullzero,type:timestamptz"          json:"scheduled_at"`
	ViewCount     uint64         `bun:"view_count,notnull,default:0,type:bigint"        json:"view_count"`
	LexicalState  *string        `bun:"lexical_state,nullzero,type:text"                 json:"lexical_state"`
	AuthorID      string         `bun:"author_id,notnull,type:varchar(20)"                   json:"author_id"`
	Type          PostType       `bun:"type,notnull,default:'post',type:varchar(50)"    json:"type"`
	Visibility    PostVisibility `bun:"visibility,notnull,default:'public',type:varchar(50)" json:"visibility"`
	Locale        *string        `bun:"locale,nullzero,type:varchar(10)"                 json:"locale"`
	CreatedAt     time.Time      `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt     time.Time      `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
	DeletedAt     time.Time      `bun:"deleted_at,soft_delete,nullzero,type:timestamptz"                       json:"-"`
	CreatedBy     *string        `bun:"created_by,nullzero,type:varchar(20)"                 json:"created_by"`
	UpdatedBy     *string        `bun:"updated_by,nullzero,type:varchar(20)"                 json:"updated_by"`
	DeletedBy     *string        `bun:"deleted_by,nullzero,type:varchar(20)"                 json:"deleted_by"`

	// Loaded separately from blog_post_tags; never written as columns.
	Tags   []BlogPostTagInfo `bun:"-" json:"tags"`
	TagIDs []string          `bun:"-" json:"tag_ids"`
}

// BlogPostTagInfo is the tag data exposed alongside a post.
type BlogPostTagInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type BlogCategoryWithPostCount struct {
	*BlogCategory
	PostCount int `bun:"post_count" json:"post_count"`
}

type Task struct {
	bun.BaseModel `bun:"table:tasks,alias:t"`
	ID            string       `bun:"id,pk,type:varchar(20)"                              json:"id"`
	TaskID        string       `bun:"task_id,notnull,type:varchar(50),unique"             json:"task_id"`
	Title         string       `bun:"title,notnull,type:varchar(500)"                     json:"title"`
	Status        TaskStatus   `bun:"status,notnull,default:'todo',type:varchar(50)"      json:"status"`
	Label         TaskLabel    `bun:"label,notnull,type:varchar(50)"                      json:"label"`
	Priority      TaskPriority `bun:"priority,notnull,default:'medium',type:varchar(50)"  json:"priority"`
	HTML          *string      `bun:"html,nullzero,type:text"                             json:"html"`
	Lexical       *string      `bun:"lexical,nullzero,type:text"                          json:"lexical"`
	Description   *string      `bun:"description,nullzero,type:text"                      json:"description"`
	DueAt         *time.Time   `bun:"due_at,nullzero,type:timestamptz"                    json:"due_at"`
	AssigneeID    *string      `bun:"assignee_id,nullzero,type:varchar(36)"               json:"assignee_id"`
	EnableNotice  *bool        `bun:"enable_notice,nullzero,type:bool,default:false"      json:"enable_notice"`
	ReminderAt    *time.Time   `bun:"reminder_at,nullzero,type:timestamptz"               json:"reminder_at"`
	TypeReminder  *int         `bun:"type_reminder,nullzero,type:int,default:0"           json:"type_reminder"`
	CreatedAt     time.Time    `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt     time.Time    `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
	DeletedAt     time.Time    `bun:"deleted_at,soft_delete,nullzero,type:timestamptz"                       json:"-"`
	CreatedBy     *string      `bun:"created_by,nullzero,type:varchar(20)"                 json:"created_by"`
	UpdatedBy     *string      `bun:"updated_by,nullzero,type:varchar(20)"                 json:"updated_by"`
	DeletedBy     *string      `bun:"deleted_by,nullzero,type:varchar(20)"                 json:"deleted_by"`
}

type Note struct {
	bun.BaseModel `bun:"table:notes,alias:n"`
	ID            string    `bun:"id,pk,type:varchar(20)"                              json:"id"`
	Title         string    `bun:"title,notnull,type:varchar(255)"                     json:"title"`
	SourceUrl     []string  `bun:"source_url,notnull,type:varchar(2048)[]"             json:"source_url"`
	Status        string    `bun:"status,notnull,default:'draft',type:varchar(50)"     json:"status"`
	HTML          *string   `bun:"html,nullzero,type:text"                             json:"html"`
	Lexical       *string   `bun:"lexical,nullzero,type:text"                          json:"lexical"`
	Description   *string   `bun:"description,nullzero,type:text"                      json:"description"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt     time.Time `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
	DeletedAt     time.Time `bun:"deleted_at,soft_delete,nullzero,type:timestamptz"                       json:"-"`
	CreatedBy     *string   `bun:"created_by,nullzero,type:varchar(20)"                 json:"created_by"`
	UpdatedBy     *string   `bun:"updated_by,nullzero,type:varchar(20)"                 json:"updated_by"`
	DeletedBy     *string   `bun:"deleted_by,nullzero,type:varchar(20)"                 json:"deleted_by"`
}

type NoteTag struct {
	bun.BaseModel `bun:"table:note_tags"`
	NoteID        string `bun:"note_id,pk,type:varchar(20)" json:"note_id"`
	TagID         string `bun:"tag_id,pk,type:varchar(20)" json:"tag_id"`
}

type NoteTagRow struct {
	NoteID string `bun:"note_id"`
	ID     string `bun:"id"`
	Name   string `bun:"name"`
	Slug   string `bun:"slug"`
}

type Drawing struct {
	bun.BaseModel `bun:"table:drawings,alias:d"`
	ID            string    `bun:"id,pk,type:varchar(20)" json:"id"`
	OwnerID       string    `bun:"owner_id,notnull,type:varchar(20)" json:"owner_id"`
	Title         string    `bun:"title,notnull,type:varchar(255)" json:"title"`
	Elements      []JSON    `bun:"elements,notnull,type:json" json:"elements"`
	AppState      JSON      `bun:"app_state,notnull,type:json" json:"app_state"`
	Files         JSON      `bun:"files,notnull,type:json" json:"files"`
	CreatedAt     time.Time `bun:"created_at,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt     time.Time `bun:"updated_at,nullzero,type:timestamptz" json:"updated_at"`
	DeletedAt     time.Time `bun:"deleted_at,soft_delete,nullzero,type:timestamptz"                       json:"-"`
	CreatedBy     *string   `bun:"created_by,nullzero,type:varchar(20)"                 json:"created_by"`
	UpdatedBy     *string   `bun:"updated_by,nullzero,type:varchar(20)"                 json:"updated_by"`
	DeletedBy     *string   `bun:"deleted_by,nullzero,type:varchar(20)"                 json:"deleted_by"`
}

type TimetableEntry struct {
	bun.BaseModel `bun:"table:timetable_entries,alias:te"`
	ID            string     `bun:"id,pk,type:varchar(20)" json:"id"`
	AuthorID      string     `bun:"author_id,notnull,type:varchar(255)" json:"author_id"`
	Subject       string     `bun:"subject,notnull,type:varchar(255)" json:"subject"`
	DayOfWeek     int        `bun:"day_of_week,notnull" json:"day_of_week"`
	StartTime     string     `bun:"start_time,notnull,type:time" json:"start_time"`
	EndTime       string     `bun:"end_time,notnull,type:time" json:"end_time"`
	Color         string     `bun:"color,notnull,default:'blue',type:varchar(20)" json:"color"`
	Note          *string    `bun:"note,nullzero,type:text" json:"note"`
	CreatedAt     time.Time  `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt     *time.Time `bun:"updated_at,nullzero,type:timestamptz" json:"updated_at"`
	DeletedAt     *time.Time `bun:"deleted_at,soft_delete,nullzero,type:timestamptz" json:"deleted_at"`
	CreatedBy     string     `bun:"created_by,notnull,type:varchar(255)" json:"created_by"`
	UpdatedBy     *string    `bun:"updated_by,nullzero,type:varchar(255)" json:"updated_by"`
	DeletedBy     *string    `bun:"deleted_by,nullzero,type:varchar(255)" json:"deleted_by"`
}

// NotificationChannel is a single delivery channel entry within a user's notification
// settings: whether it's enabled, and the token/address used to deliver to it (e.g. an
// FCM push token, a Slack/Zalo bot chat ID, a webhook URL, a phone number, or an email address).
type NotificationChannel struct {
	Channel NotificationChannelType `json:"channel"`
	Enabled bool                    `json:"enabled"`
	Token   string                  `json:"token,omitempty"`
}

type NotificationSetting struct {
	bun.BaseModel `bun:"table:notification_settings,alias:ns"`
	ID            string                `bun:"id,pk,type:varchar(20)" json:"id"`
	UserID        string                `bun:"user_id,notnull,type:varchar(20)" json:"user_id"`
	Channels      []NotificationChannel `bun:"channels,notnull,type:jsonb" json:"channels"`
	CreatedAt     time.Time             `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt     time.Time             `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
}

type Notification struct {
	bun.BaseModel `bun:"table:notifications,alias:n"`
	ID            string    `bun:"id,pk,type:varchar(20)" json:"id"`
	UserID        string    `bun:"user_id,notnull,type:varchar(20)" json:"user_id"`
	Type          string    `bun:"type,notnull,type:varchar(50)" json:"type"`
	Title         string    `bun:"title,notnull,type:varchar(255)" json:"title"`
	Message       string    `bun:"message,notnull,type:text" json:"message"`
	IsRead        bool      `bun:"is_read,notnull,default:false" json:"is_read"`
	IsDeleted     bool      `bun:"is_deleted,notnull,default:false" json:"is_deleted"`
	IsArchived    bool      `bun:"is_archived,notnull,default:false" json:"is_archived"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt     time.Time `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
}

type Quiz struct {
	bun.BaseModel   `bun:"table:quizzes,alias:q"`
	ID              string       `bun:"id,pk,type:varchar(20)"                              json:"id"`
	Title           string       `bun:"title,notnull,type:varchar(255)"                     json:"title"`
	Description     *string      `bun:"description,nullzero,type:text"                      json:"description"`
	ExamType        QuizExamType `bun:"exam_type,notnull,default:'general',type:varchar(20)" json:"exam_type"`
	Skill           *QuizSkill   `bun:"skill,nullzero,type:varchar(20)"                     json:"skill"`
	Status          QuizStatus   `bun:"status,notnull,default:'draft',type:varchar(20)"     json:"status"`
	DurationMinutes *int         `bun:"duration_minutes,nullzero,type:int"                  json:"duration_minutes"`
	CreatedAt       time.Time    `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt       time.Time    `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
	DeletedAt       time.Time    `bun:"deleted_at,soft_delete,nullzero,type:timestamptz"                       json:"-"`
	CreatedBy       *string      `bun:"created_by,nullzero,type:varchar(20)"                 json:"created_by"`
	UpdatedBy       *string      `bun:"updated_by,nullzero,type:varchar(20)"                 json:"updated_by"`
	DeletedBy       *string      `bun:"deleted_by,nullzero,type:varchar(20)"                 json:"deleted_by"`
}

type QuizQuestion struct {
	bun.BaseModel `bun:"table:quiz_questions,alias:qq"`
	ID            string    `bun:"id,pk,type:varchar(20)"          json:"id"`
	QuizID        string    `bun:"quiz_id,notnull,type:varchar(20)" json:"quiz_id"`
	Prompt        string    `bun:"prompt,notnull,type:text"        json:"prompt"`
	Options       []string  `bun:"options,notnull,type:jsonb"      json:"options"`
	CorrectIndex  int       `bun:"correct_index,notnull,type:int"  json:"correct_index"`
	Explanation   *string   `bun:"explanation,nullzero,type:text"  json:"explanation"`
	Position      int       `bun:"position,notnull,default:0,type:int" json:"position"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt     time.Time `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
}

type QuizAttempt struct {
	bun.BaseModel   `bun:"table:quiz_attempts,alias:qa"`
	ID              string         `bun:"id,pk,type:varchar(20)"           json:"id"`
	QuizID          string         `bun:"quiz_id,notnull,type:varchar(20)" json:"quiz_id"`
	Answers         map[string]int `bun:"answers,notnull,type:jsonb"       json:"answers"`
	Score           int            `bun:"score,notnull,type:int"           json:"score"`
	Total           int            `bun:"total,notnull,type:int"           json:"total"`
	DurationSeconds *int           `bun:"duration_seconds,nullzero,type:int" json:"duration_seconds"`
	CreatedAt       time.Time      `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	CreatedBy       *string        `bun:"created_by,nullzero,type:varchar(20)" json:"created_by"`
}

type FlashcardDeck struct {
	bun.BaseModel `bun:"table:flashcard_decks,alias:fd"`
	ID            string              `bun:"id,pk,type:varchar(20)"                                json:"id"`
	Title         string              `bun:"title,notnull,type:varchar(255)"                       json:"title"`
	Description   *string             `bun:"description,nullzero,type:text"                        json:"description"`
	Language      string              `bun:"language,notnull,default:'en',type:varchar(10)"        json:"language"`
	Status        FlashcardDeckStatus `bun:"status,notnull,default:'draft',type:varchar(20)"       json:"status"`
	CreatedAt     time.Time           `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt     time.Time           `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
	DeletedAt     time.Time           `bun:"deleted_at,soft_delete,nullzero,type:timestamptz"                       json:"-"`
	CreatedBy     *string             `bun:"created_by,nullzero,type:varchar(20)"                   json:"created_by"`
	UpdatedBy     *string             `bun:"updated_by,nullzero,type:varchar(20)"                   json:"updated_by"`
	DeletedBy     *string             `bun:"deleted_by,nullzero,type:varchar(20)"                   json:"deleted_by"`
}

type FlashcardCard struct {
	bun.BaseModel `bun:"table:flashcard_cards,alias:fc"`
	ID            string    `bun:"id,pk,type:varchar(20)"               json:"id"`
	DeckID        string    `bun:"deck_id,notnull,type:varchar(20)"     json:"deck_id"`
	Front         string    `bun:"front,notnull,type:text"              json:"front"`
	Back          string    `bun:"back,notnull,type:text"               json:"back"`
	Example       *string   `bun:"example,nullzero,type:text"           json:"example"`
	Phonetic      *string   `bun:"phonetic,nullzero,type:varchar(255)"  json:"phonetic"`
	Position      int       `bun:"position,notnull,default:0,type:int"  json:"position"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt     time.Time `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
}

// FlashcardReview holds the current SM-2 scheduling state for one (user, card) pair.
// It is upserted on every review — there is no separate append-only review log.
type FlashcardReview struct {
	bun.BaseModel  `bun:"table:flashcard_reviews,alias:fr"`
	ID             string           `bun:"id,pk,type:varchar(20)"                                json:"id"`
	UserID         string           `bun:"user_id,notnull,type:varchar(20)"                      json:"user_id"`
	CardID         string           `bun:"card_id,notnull,type:varchar(20)"                      json:"card_id"`
	DeckID         string           `bun:"deck_id,notnull,type:varchar(20)"                      json:"deck_id"`
	EaseFactor     float64          `bun:"ease_factor,notnull,default:2.5,type:numeric(4,2)"     json:"ease_factor"`
	IntervalDays   int              `bun:"interval_days,notnull,default:0,type:int"              json:"interval_days"`
	Repetitions    int              `bun:"repetitions,notnull,default:0,type:int"                json:"repetitions"`
	DueAt          time.Time        `bun:"due_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"due_at"`
	LastReviewedAt *time.Time       `bun:"last_reviewed_at,nullzero,type:timestamptz"            json:"last_reviewed_at"`
	LastRating     *FlashcardRating `bun:"last_rating,nullzero,type:varchar(20)"                 json:"last_rating"`
	CreatedAt      time.Time        `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt      time.Time        `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
}

// NotificationChannelVerification links a channel (e.g. zalo_bot) to a user by having the
// user copy a generated code into that channel's own app, then having the channel's webhook
// report the code back along with the sender's platform-specific ID (ExtendID), which becomes
// that channel's Token once verified.
type NotificationChannelVerification struct {
	bun.BaseModel `bun:"table:notification_channel_verifications,alias:ncv"`
	ID            string                    `bun:"id,pk,type:varchar(20)" json:"id"`
	UserID        string                    `bun:"user_id,notnull,type:varchar(20)" json:"user_id"`
	Channel       NotificationChannelType   `bun:"channel,notnull,type:varchar(50)" json:"channel"`
	Code          string                    `bun:"code,notnull,type:varchar(50)" json:"code"`
	ExtendID      string                    `bun:"extend_id,type:varchar(255)" json:"extend_id,omitempty"`
	Status        ChannelVerificationStatus `bun:"status,notnull,type:varchar(20)" json:"status"`
	ExpiresAt     time.Time                 `bun:"expires_at,notnull,type:timestamptz" json:"expires_at"`
	VerifiedAt    *time.Time                `bun:"verified_at,type:timestamptz" json:"verified_at,omitempty"`
	CreatedAt     time.Time                 `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt     time.Time                 `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
}

// BotChatMessage is a single message exchanged between a Zalo user and the bot. ChatID is the
// Zalo chat/sender ID (the conversation key and the address we send replies back to); UserID is
// the resolved internal account when the Zalo channel is linked, otherwise empty. Direction is
// inbound (user -> bot) or outbound (bot/admin -> user); Sender is user, bot, or admin.
type BotChatMessage struct {
	bun.BaseModel `bun:"table:bot_chat_messages,alias:bcm"`
	ID            string    `bun:"id,pk,type:varchar(20)" json:"id"`
	ChatID        string    `bun:"chat_id,notnull,type:varchar(255)" json:"chat_id"`
	MessageID     string    `bun:"message_id,type:varchar(255)" json:"message_id,omitempty"`
	UserID        string    `bun:"user_id,type:varchar(20)" json:"user_id,omitempty"`
	SenderName    string    `bun:"sender_name,type:varchar(255)" json:"sender_name,omitempty"`
	Direction     string    `bun:"direction,notnull,type:varchar(10)" json:"direction"`
	Sender        string    `bun:"sender,notnull,type:varchar(10)" json:"sender"`
	Text          string    `bun:"text,notnull" json:"text"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
}

// BotChatConversation is the per-chat summary shown in the backoffice Chats inbox: one row per
// Zalo chat, carrying the most recent message and the total message count.
type BotChatConversation struct {
	ChatID       string    `bun:"chat_id" json:"chat_id"`
	UserID       string    `bun:"user_id" json:"user_id,omitempty"`
	UserName     string    `bun:"user_name" json:"user_name,omitempty"`
	LastText     string    `bun:"last_text" json:"last_text"`
	LastSender   string    `bun:"last_sender" json:"last_sender"`
	LastAt       time.Time `bun:"last_at" json:"last_at"`
	MessageCount int       `bun:"message_count" json:"message_count"`
}
