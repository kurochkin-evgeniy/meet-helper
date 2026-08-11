package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"meet-helper/internal/config"
	"meet-helper/internal/domain"
)

type DeepSeekClient struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
	timeout    time.Duration
}

func NewDeepSeek(cfg *config.Config) *DeepSeekClient {
	return &DeepSeekClient{
		baseURL: cfg.DeepSeekBaseURL,
		apiKey:  cfg.DeepSeekAPIKey,
		model:   cfg.DeepSeekModel,
		timeout: cfg.LLMTimeout,
		httpClient: &http.Client{
			Timeout: cfg.LLMTimeout,
		},
	}
}

func (c *DeepSeekClient) Summarize(ctx context.Context, transcription string) (string, error) {
	slog.Info("deepseek: summarizing", "length", len(transcription))
	messages := []chatMessage{
		{Role: "system", Content: "Ты — ассистент для конспектирования встреч. Сделай краткую выжимку встречи на русском языке на основе транскрипции. Выдели ключевые решения, договорённости и задачи. Ответ должен быть 3-5 предложений."},
		{Role: "user", Content: transcription},
	}
	return c.chat(ctx, messages)
}

func (c *DeepSeekClient) Answer(ctx context.Context, question, contextText string) (string, error) {
	slog.Info("deepseek: answering", "question", question)
	messages := []chatMessage{
		{Role: "system", Content: "Ты — ассистент для конспектирования встреч. Ответь на вопрос пользователя на русском языке, используя ТОЛЬКО контекст встречи. Если в контексте нет ответа, сообщи об этом."},
		{Role: "user", Content: fmt.Sprintf("Контекст встречи:\n%s\n\nВопрос: %s", contextText, question)},
	}
	return c.chat(ctx, messages)
}

func (c *DeepSeekClient) chat(ctx context.Context, messages []chatMessage) (string, error) {
	body := chatRequest{
		Model:    c.model,
		Messages: messages,
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("deepseek marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/v1/chat/completions", bytes.NewReader(jsonBody))
	if err != nil {
		return "", fmt.Errorf("deepseek request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if isTimeout(err) {
			return "", fmt.Errorf("deepseek call: %w: %w", domain.ErrExternalTimeout, err)
		}
		return "", fmt.Errorf("deepseek call: %w: %w", domain.ErrExternalUnavailable, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("deepseek read: %w", err)
	}

	if resp.StatusCode >= 500 {
		return "", fmt.Errorf("deepseek server error %d: %s: %w", resp.StatusCode, string(respBody), domain.ErrExternalUnavailable)
	}

	var cr chatResponse
	if err := json.Unmarshal(respBody, &cr); err != nil {
		return "", fmt.Errorf("deepseek unmarshal: %w", err)
	}
	if cr.Error != nil {
		return "", fmt.Errorf("deepseek api error: %s: %w", cr.Error.Message, domain.ErrExternalUnavailable)
	}
	if len(cr.Choices) == 0 {
		return "", domain.ErrExternalUnavailable
	}
	return cr.Choices[0].Message.Content, nil
}

var _ domain.LLMClient = (*DeepSeekClient)(nil)
