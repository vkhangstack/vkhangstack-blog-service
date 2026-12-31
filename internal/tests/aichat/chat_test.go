package aichat

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"

	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/handler"
	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/repository"
	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/snowflake"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/services"
	"github.com/vkhangstack/hexagonal-architecture/internal/logger"
)

type fakeTutor struct {
	err  error
	seen []*domain.AIChatMessage
}

func (f *fakeTutor) Reply(_ context.Context, _ domain.AIChatMode, _ domain.AIChatLevel, history []*domain.AIChatMessage) (string, error) {
	f.seen = history
	return "re: " + history[len(history)-1].Content, f.err
}

type chatResponse struct {
	Error   int    `json:"error"`
	Message string `json:"message"`
	Data    struct {
		Chat     domain.AIChat          `json:"chat"`
		Messages []domain.AIChatMessage `json:"messages"`
	} `json:"data"`
}

// Needs a disposable Postgres database, given by AI_CHAT_TEST_DSN: it drops the AI chat tables.
func TestAIChatFlow(t *testing.T) {
	dsn := os.Getenv("AI_CHAT_TEST_DSN")
	if dsn == "" {
		t.Skip("AI_CHAT_TEST_DSN is not set")
	}
	if logger.Log == nil {
		logger.Log = logrus.New()
	}
	ctx := context.Background()
	db := bun.NewDB(sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn))), pgdialect.New())
	t.Cleanup(func() { _ = db.Close() })
	for _, direction := range []string{"down", "up"} {
		migration, err := os.ReadFile("../../migrations/20261231000002_ai_chat." + direction + ".sql")
		require.NoError(t, err)
		_, err = db.ExecContext(ctx, string(migration))
		require.NoError(t, err)
	}

	repo := repository.NewDB(db, nil, nil, snowflake.NewNode(1))
	tutor := &fakeTutor{}
	newRouter := func(svc *services.AIChatService) *gin.Engine {
		gin.SetMode(gin.TestMode)
		h := handler.NewAIChatHandler(svc)
		router := gin.New()
		router.Use(func(c *gin.Context) { c.Set("user_id", c.GetHeader("X-User")) })
		router.GET("/ai-chats", h.List)
		router.POST("/ai-chats", h.Start)
		router.GET("/ai-chats/:id", h.Get)
		router.POST("/ai-chats/:id/messages", h.Send)
		router.DELETE("/ai-chats/:id", h.Delete)
		return router
	}
	router := newRouter(services.NewAIChatService(repo, tutor, services.NewRateLimiter(1000, 1)))
	raw := func(router *gin.Engine, user, method, path, body string) []byte {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-User", user)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
		return rec.Body.Bytes()
	}
	do := func(user, method, path, body string) (got chatResponse) {
		response := raw(router, user, method, path, body)
		err := json.Unmarshal(response, &got)
		// Validation errors carry a list in data instead of a chat.
		if got.Error != domain.ErrorCodePayloadBadRequest {
			require.NoError(t, err, string(response))
		}
		return got
	}
	list := func(user string) []domain.AIChat {
		var got struct{ Data []domain.AIChat }
		require.NoError(t, json.Unmarshal(raw(router, user, "GET", "/ai-chats", ""), &got))
		require.NotNil(t, got.Data)
		return got.Data
	}
	start := func(content string) string {
		return fmt.Sprintf(`{"mode":"conversation","level":"beginner","content":%q}`, content)
	}

	// Start, continue, and read back in order.
	first := do("alice", "POST", "/ai-chats", start("  hello\nthere  "))
	require.Zero(t, first.Error, first.Message)
	require.Equal(t, "hello there", first.Data.Chat.Title)
	chat := "/ai-chats/" + first.Data.Chat.ID
	require.Zero(t, do("alice", "POST", "/ai-chats", start("another")).Error)
	sent := do("alice", "POST", chat+"/messages", `{"content":"two"}`)
	require.Zero(t, sent.Error, sent.Message)
	require.Len(t, sent.Data.Messages, 2)
	var contents []string
	for _, m := range do("alice", "GET", chat, "").Data.Messages {
		contents = append(contents, m.Role+":"+m.Content)
	}
	require.Equal(t, []string{"user:hello\nthere", "assistant:re: hello\nthere", "user:two", "assistant:re: two"}, contents)
	require.Len(t, tutor.seen, 3)
	require.Equal(t, first.Data.Chat.ID, list("alice")[0].ID, "the chat used last comes first")

	// Other users can neither see, use nor delete it.
	require.Empty(t, list("bob"))
	for _, got := range []chatResponse{
		do("bob", "GET", chat, ""), do("bob", "POST", chat+"/messages", `{"content":"x"}`), do("bob", "DELETE", chat, ""),
	} {
		require.Equal(t, domain.ErrorCodeAIChatNotFound, got.Error)
		require.Empty(t, got.Data.Messages)
	}

	// Bad input and tutor failures store nothing, and provider details stay out of the response.
	require.Equal(t, domain.ErrorCodePayloadBadRequest, do("alice", "POST", "/ai-chats", `{"mode":"x","level":"beginner","content":"a"}`).Error)
	require.Equal(t, domain.ErrorCodePayloadBadRequest, do("alice", "POST", chat+"/messages", `{"content":"   "}`).Error)
	tutor.err = errors.New("secret provider detail")
	failed := do("alice", "POST", chat+"/messages", `{"content":"three"}`)
	require.Equal(t, domain.ErrorCodeAIUnavailable, failed.Error)
	require.NotContains(t, failed.Message, "secret")
	require.NotZero(t, do("alice", "POST", "/ai-chats", start("fails")).Error)
	tutor.err = nil
	require.Len(t, do("alice", "GET", chat, "").Data.Messages, 4)
	require.Len(t, list("alice"), 2)

	// The history sent to the tutor is capped and still starts with the user.
	for i := range 25 {
		require.Zero(t, do("alice", "POST", chat+"/messages", fmt.Sprintf(`{"content":"n%d"}`, i)).Error)
	}
	require.Len(t, tutor.seen, 41)
	require.Equal(t, domain.AIChatRoleUser, tutor.seen[0].Role)
	require.Equal(t, "n24", tutor.seen[40].Content)

	// Deleting removes the messages too.
	require.Zero(t, do("alice", "DELETE", chat, "").Error)
	left, err := db.NewSelect().Model((*domain.AIChatMessage)(nil)).Where("chat_id = ?", first.Data.Chat.ID).Count(ctx)
	require.NoError(t, err)
	require.Zero(t, left)

	// Rate limit is per user; without a tutor, sending is refused but the list still works.
	limited := newRouter(services.NewAIChatService(repo, tutor, services.NewRateLimiter(1, 0.001)))
	code := func(router *gin.Engine, user string) (got chatResponse) {
		require.NoError(t, json.Unmarshal(raw(router, user, "POST", "/ai-chats", start("hi")), &got))
		return got
	}
	require.Zero(t, code(limited, "carol").Error)
	require.Equal(t, domain.ErrorCodeTooManyRequests, code(limited, "carol").Error)
	require.Zero(t, code(limited, "dave").Error)
	off := newRouter(services.NewAIChatService(repo, nil, services.NewRateLimiter(1, 1)))
	require.Equal(t, domain.ErrorCodeAIUnavailable, code(off, "erin").Error)
}
