package ai

import (
	"fmt"

	"github.com/vkhangstack/hexagonal-architecture/internal/config"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/ports"
)

// provider is everything an LLM backend implements.
type provider interface {
	ports.QuizGenerator
	ports.FlashcardGenerator
	ports.EnglishTutor
}

// newProvider returns nil (no error) when no API key is configured — the AI
// features are simply disabled in that case.
func newProvider(cfg config.AIConfig) (provider, error) {
	if cfg.APIKey == "" {
		return nil, nil
	}

	switch cfg.Provider {
	case "claude", "anthropic", "":
		return NewClaudeGenerator(cfg.APIKey, cfg.Model), nil
	case "openai", "chatgpt":
		return newOpenAICompat(cfg, defaultOpenAIModel, defaultOpenAIBaseURL), nil
	case "kimi", "moonshot":
		return newOpenAICompat(cfg, defaultKimiModel, defaultKimiBaseURL), nil
	default:
		return nil, fmt.Errorf("unknown AI provider: %q (supported: claude, openai, kimi)", cfg.Provider)
	}
}

func newOpenAICompat(cfg config.AIConfig, model, baseURL string) *OpenAICompatGenerator {
	if cfg.Model != "" {
		model = cfg.Model
	}
	if cfg.BaseURL != "" {
		baseURL = cfg.BaseURL
	}
	return NewOpenAICompatGenerator(cfg.APIKey, model, baseURL)
}

// NewQuizGenerator builds the QuizGenerator for the configured provider, or nil without an API key.
func NewQuizGenerator(cfg config.AIConfig) (ports.QuizGenerator, error) {
	p, err := newProvider(cfg)
	if p == nil {
		return nil, err
	}
	return p, nil
}

// NewFlashcardGenerator builds the FlashcardGenerator for the configured provider, or nil without an API key.
func NewFlashcardGenerator(cfg config.AIConfig) (ports.FlashcardGenerator, error) {
	p, err := newProvider(cfg)
	if p == nil {
		return nil, err
	}
	return p, nil
}

// NewEnglishTutor builds the EnglishTutor for the configured provider, or nil without an API key.
func NewEnglishTutor(cfg config.AIConfig) (ports.EnglishTutor, error) {
	p, err := newProvider(cfg)
	if p == nil {
		return nil, err
	}
	return p, nil
}
