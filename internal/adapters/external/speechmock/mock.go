package speechmock

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"meet-helper/internal/domain"
)

type SpeechClient struct{}

var _ domain.SpeechClient = (*SpeechClient)(nil)

func New() *SpeechClient { return &SpeechClient{} }

func (c *SpeechClient) Transcribe(ctx context.Context, filePath string) (string, error) {
	slog.Info("speech mock: transcribing", "file", filePath)

	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == ".txt" {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}

	txtPath := strings.TrimSuffix(filePath, ext) + ".txt"
	if data, err := os.ReadFile(txtPath); err == nil {
		return string(data), nil
	}

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(100 * time.Millisecond):
	}
	return "[Тестовая транскрипция встречи. Обсуждались сроки проекта, распределение задач, планы на спринт.]", nil
}
