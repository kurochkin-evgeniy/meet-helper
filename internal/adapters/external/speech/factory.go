package speech

import (
	"meet-helper/internal/adapters/external/speechmock"
	"meet-helper/internal/config"
	"meet-helper/internal/domain"
)

func New(cfg *config.Config) domain.SpeechClient {
	switch cfg.SpeechProvider {
	case "speechmatics":
		return NewSpeechmatics(cfg)
	default:
		return speechmock.New()
	}
}
