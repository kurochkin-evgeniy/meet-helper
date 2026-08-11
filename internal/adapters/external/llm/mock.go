package llm

import (
	"context"
	"log/slog"
	"meet-helper/internal/domain"
	"time"
)

type MockClient struct{}

func NewMock() *MockClient { return &MockClient{} }

func (c *MockClient) Summarize(ctx context.Context, transcription string) (string, error) {
	slog.Info("llm mock: summarizing")
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(50 * time.Millisecond):
	}
	return "[Краткая выжимка: на встрече обсудили сроки проекта, распределили задачи, согласовали план на следующий спринт.]", nil
}

func (c *MockClient) Answer(ctx context.Context, question, contextText string) (string, error) {
	slog.Info("llm mock: answering", "question", question)
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(50 * time.Millisecond):
	}
	return "[Mock ответ: на основе контекста встречи, " + question + " — да, решение было принято.]", nil
}

var _ domain.LLMClient = (*MockClient)(nil)
