package llm

import (
	"meet-helper/internal/config"
	"meet-helper/internal/domain"
)

func New(cfg *config.Config) domain.LLMClient {
	switch cfg.LLMProvider {
	case "deepseek":
		return NewDeepSeek(cfg)
	case "gigachat":
		return NewGigaChat(cfg)
	default:
		return NewMock()
	}
}
