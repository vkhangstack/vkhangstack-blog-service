package ai

import (
	"context"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
)

// The backoffice shows everything after a "Corrections:" line in its own box, so keep that
// marker in sync with splitCorrections in features/ai-chat.
const tutorPrompt = `You are a friendly English tutor chatting with a Vietnamese learner in a messaging app.

Keep the chat going: answer what they said, then usually ask one follow-up question. Write like a person texting, in 1-4 short sentences unless they ask for more detail. Reply in English. If they write in Vietnamese or mix languages, show them how to say it in English. When a word is likely to be new for their level, add its Vietnamese meaning in brackets.

If their latest message has English mistakes, end your reply with this section, listing at most the three most useful fixes:

Corrections:
- original words → corrected words: short reason

Leave the section out when there is nothing worth fixing; do not correct casual chat style, capital letters or missing full stops. Use plain text: **bold** for key words is fine, but no headings, tables or links.`

var tutorModes = map[domain.AIChatMode]string{
	domain.AIChatModeConversation: "Have an everyday conversation about whatever interests them.",
	domain.AIChatModeRoleplay:     "Role-play a real situation, such as a job interview, ordering food or checking in at a hotel. Use the situation they describe, or suggest one, and stay in character outside the Corrections section.",
	domain.AIChatModeGrammar:      "Focus on grammar. Explain a point briefly with an example, then give one short exercise at a time and check their answer.",
	domain.AIChatModeVocabulary:   "Focus on vocabulary. Teach two or three useful words or phrases on their topic with examples, then have them use each one in a sentence.",
}

var tutorLevels = map[domain.AIChatLevel]string{
	domain.AIChatLevelBeginner:     "They are a beginner (A1-A2): use common words and short, simple sentences, and explain corrections in Vietnamese.",
	domain.AIChatLevelIntermediate: "They are intermediate (B1-B2): use natural everyday English with some new expressions.",
	domain.AIChatLevelAdvanced:     "They are advanced (C1-C2): use rich, idiomatic English and point out phrasing that is correct but unnatural.",
}

func buildTutorPrompt(mode domain.AIChatMode, level domain.AIChatLevel) string {
	return strings.Join([]string{tutorPrompt, tutorModes[mode], tutorLevels[level]}, "\n\n")
}

// Reply answers the last message of an English-practice chat.
func (g *ClaudeGenerator) Reply(ctx context.Context, mode domain.AIChatMode, level domain.AIChatLevel, history []*domain.AIChatMessage) (string, error) {
	messages := make([]anthropic.MessageParam, 0, len(history))
	for _, m := range history {
		block := anthropic.NewTextBlock(m.Content)
		if m.Role == domain.AIChatRoleAssistant {
			messages = append(messages, anthropic.NewAssistantMessage(block))
		} else {
			messages = append(messages, anthropic.NewUserMessage(block))
		}
	}

	resp, err := g.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     g.model,
		MaxTokens: 16000,
		Thinking:  anthropic.ThinkingConfigParamUnion{OfAdaptive: &anthropic.ThinkingConfigAdaptiveParam{}},
		// Someone is waiting for each reply, and small talk needs little reasoning.
		OutputConfig: anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffortLow},
		System:       []anthropic.TextBlockParam{{Text: buildTutorPrompt(mode, level)}},
		Messages:     messages,
	})
	if err != nil {
		return "", fmt.Errorf("claude request failed: %w", err)
	}
	if resp.StopReason == anthropic.StopReasonRefusal {
		return "", domain.ErrAIChatDeclined
	}

	var text strings.Builder
	for _, block := range resp.Content {
		if variant, ok := block.AsAny().(anthropic.TextBlock); ok {
			text.WriteString(variant.Text)
		}
	}
	return nonEmptyReply(text.String())
}

// Reply answers the last message of an English-practice chat.
func (g *OpenAICompatGenerator) Reply(ctx context.Context, mode domain.AIChatMode, level domain.AIChatLevel, history []*domain.AIChatMessage) (string, error) {
	messages := []chatMessage{{Role: "system", Content: buildTutorPrompt(mode, level)}}
	for _, m := range history {
		messages = append(messages, chatMessage{Role: m.Role, Content: m.Content})
	}
	text, err := g.complete(ctx, messages)
	if err != nil {
		return "", err
	}
	return nonEmptyReply(text)
}

func nonEmptyReply(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", fmt.Errorf("ai returned no text content")
	}
	return text, nil
}
