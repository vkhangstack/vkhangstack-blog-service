package domain

import (
	"errors"
	"time"

	"github.com/uptrace/bun"
)

var (
	ErrAIChatNotFound    = errors.New("chat not found")
	ErrAIChatRateLimited = errors.New("too many messages, please wait a moment and try again")
	ErrAIChatEmpty       = errors.New("message is empty")
	ErrAINotConfigured   = errors.New("AI chat is not configured (set AI_PROVIDER and AI_API_KEY)")
	// ErrAIChatDeclined is returned when the model refuses to answer a message.
	ErrAIChatDeclined = errors.New("the AI tutor can't help with that message, try rephrasing it")
	// ErrAIChatUnavailable hides provider details from the client; the cause is logged.
	ErrAIChatUnavailable = errors.New("the AI tutor could not reply, please try again")
)

const (
	AIChatRoleUser      = "user"
	AIChatRoleAssistant = "assistant"
)

// AIChatMode is what the learner wants to practise.
type AIChatMode string

const (
	AIChatModeConversation AIChatMode = "conversation"
	AIChatModeRoleplay     AIChatMode = "roleplay"
	AIChatModeGrammar      AIChatMode = "grammar"
	AIChatModeVocabulary   AIChatMode = "vocabulary"
)

// AIChatLevel is the learner's English level.
type AIChatLevel string

const (
	AIChatLevelBeginner     AIChatLevel = "beginner"
	AIChatLevelIntermediate AIChatLevel = "intermediate"
	AIChatLevelAdvanced     AIChatLevel = "advanced"
)

// AIChat is one English-practice conversation between a user and the AI tutor.
type AIChat struct {
	bun.BaseModel `bun:"table:ai_chats,alias:ac"`
	ID            string      `bun:"id,pk,type:varchar(20)" json:"id"`
	UserID        string      `bun:"user_id,notnull,type:varchar(20)" json:"-"`
	Title         string      `bun:"title,notnull,type:varchar(255)" json:"title"`
	Mode          AIChatMode  `bun:"mode,notnull,type:varchar(20)" json:"mode"`
	Level         AIChatLevel `bun:"level,notnull,type:varchar(20)" json:"level"`
	CreatedAt     time.Time   `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
	UpdatedAt     time.Time   `bun:"updated_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"updated_at"`
}

type AIChatMessage struct {
	bun.BaseModel `bun:"table:ai_chat_messages,alias:acm"`
	ID            string    `bun:"id,pk,type:varchar(20)" json:"id"`
	ChatID        string    `bun:"chat_id,notnull,type:varchar(20)" json:"chat_id"`
	Role          string    `bun:"role,notnull,type:varchar(10)" json:"role"`
	Content       string    `bun:"content,notnull,type:text" json:"content"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp,type:timestamptz" json:"created_at"`
}

// StartAIChatRequest opens a chat with its first message.
type StartAIChatRequest struct {
	Mode    AIChatMode  `json:"mode" binding:"required,oneof=conversation roleplay grammar vocabulary"`
	Level   AIChatLevel `json:"level" binding:"required,oneof=beginner intermediate advanced"`
	Content string      `json:"content" binding:"required,max=4000"`
}

type SendAIChatMessageRequest struct {
	Content string `json:"content" binding:"required,max=4000"`
}

// AIChatWithMessages is a chat with some of its messages, oldest first.
type AIChatWithMessages struct {
	Chat     *AIChat          `json:"chat"`
	Messages []*AIChatMessage `json:"messages"`
}
