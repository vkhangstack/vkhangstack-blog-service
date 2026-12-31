package aichat

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/ai"
	"github.com/vkhangstack/hexagonal-architecture/internal/config"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
)

var history = []*domain.AIChatMessage{
	{Role: domain.AIChatRoleUser, Content: "hi"},
	{Role: domain.AIChatRoleAssistant, Content: "Hello! How are you?"},
	{Role: domain.AIChatRoleUser, Content: "I is fine"},
}

// fakeProvider answers every request with response and records the last path and body.
func fakeProvider(t *testing.T, response string) (url string, path *string, body *map[string]any) {
	t.Helper()
	path, body = new(string), new(map[string]any)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*path = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, response)
	}))
	t.Cleanup(server.Close)
	return server.URL, path, body
}

func TestClaudeTutor(t *testing.T) {
	reply := func(response string) (string, map[string]any, error) {
		url, path, body := fakeProvider(t, response)
		t.Setenv("ANTHROPIC_BASE_URL", url)
		tutor, err := ai.NewEnglishTutor(config.AIConfig{Provider: "claude", APIKey: "k"})
		require.NoError(t, err)
		text, err := tutor.Reply(context.Background(), domain.AIChatModeGrammar, domain.AIChatLevelBeginner, history)
		require.Equal(t, "/v1/messages", *path)
		return text, *body, err
	}

	text, body, err := reply(`{"type":"message","role":"assistant","stop_reason":"end_turn","content":[
		{"type":"thinking","thinking":"hidden","signature":"s"},{"type":"text","text":" Great! "}]}`)
	require.NoError(t, err)
	require.Equal(t, "Great!", text)
	require.Equal(t, map[string]any{"effort": "low"}, body["output_config"])
	system := body["system"].([]any)[0].(map[string]any)["text"].(string)
	require.Contains(t, system, "Focus on grammar")
	require.Contains(t, system, "beginner")
	var roles []string
	for _, m := range body["messages"].([]any) {
		roles = append(roles, m.(map[string]any)["role"].(string))
	}
	require.Equal(t, []string{"user", "assistant", "user"}, roles)

	_, _, err = reply(`{"type":"message","role":"assistant","stop_reason":"refusal","content":[]}`)
	require.ErrorIs(t, err, domain.ErrAIChatDeclined)
	_, _, err = reply(`{"type":"message","role":"assistant","stop_reason":"end_turn","content":[]}`)
	require.Error(t, err)
}

func TestOpenAICompatibleTutor(t *testing.T) {
	url, path, body := fakeProvider(t, `{"choices":[{"message":{"content":"Great!"}}]}`)
	tutor, err := ai.NewEnglishTutor(config.AIConfig{Provider: "openai", APIKey: "k", BaseURL: url})
	require.NoError(t, err)
	text, err := tutor.Reply(context.Background(), domain.AIChatModeRoleplay, domain.AIChatLevelAdvanced, history)
	require.NoError(t, err)
	require.Equal(t, "Great!", text)
	require.Equal(t, "/chat/completions", *path)
	messages := (*body)["messages"].([]any)
	require.Len(t, messages, 4)
	require.Contains(t, messages[0].(map[string]any)["content"], "Role-play")
	require.Equal(t, map[string]any{"role": "user", "content": "I is fine"}, messages[3])
}

func TestTutorIsNilWithoutAPIKey(t *testing.T) {
	tutor, err := ai.NewEnglishTutor(config.AIConfig{Provider: "claude"})
	require.NoError(t, err)
	require.Nil(t, tutor)
	_, err = ai.NewEnglishTutor(config.AIConfig{Provider: "nope", APIKey: "k"})
	require.Error(t, err)
}
