package llm

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"meet-helper/internal/config"
	"meet-helper/internal/domain"
)

type oauthResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresAt   int64  `json:"expires_at"`
	ExpiresIn   int64  `json:"expires_in"`
}

type GigaChatClient struct {
	authURL      string
	baseURL      string
	clientID     string
	clientSecret string
	scope        string
	model        string
	httpClient   *http.Client
	timeout      time.Duration

	mu        sync.Mutex
	token     string
	expiresAt time.Time
}

func NewGigaChat(cfg *config.Config) *GigaChatClient {
	return &GigaChatClient{
		authURL:      cfg.GigaChatAuthURL,
		baseURL:      cfg.GigaChatBaseURL,
		clientID:     cfg.GigaChatClientID,
		clientSecret: cfg.GigaChatClientSecret,
		scope:        cfg.GigaChatScope,
		model:        cfg.GigaChatModel,
		timeout:      cfg.LLMTimeout,
		httpClient: &http.Client{
			Timeout: cfg.LLMTimeout,
		},
	}
}

func (c *GigaChatClient) Summarize(ctx context.Context, transcription string) (string, error) {
	slog.Info("gigachat: summarizing", "length", len(transcription))
	messages := []chatMessage{
		{Role: "system", Content: "Ты — ассистент для конспектирования встреч. Сделай краткую выжимку встречи на русском языке на основе транскрипции. Выдели ключевые решения, договорённости и задачи. Ответ должен быть 3-5 предложений."},
		{Role: "user", Content: transcription},
	}
	return c.chat(ctx, messages)
}

func (c *GigaChatClient) Answer(ctx context.Context, question, contextText string) (string, error) {
	slog.Info("gigachat: answering", "question", question)
	messages := []chatMessage{
		{Role: "system", Content: "Ты — ассистент для конспектирования встреч. Ответь на вопрос пользователя на русском языке, используя ТОЛЬКО контекст встречи. Если в контексте нет ответа, сообщи об этом."},
		{Role: "user", Content: fmt.Sprintf("Контекст встречи:\n%s\n\nВопрос: %s", contextText, question)},
	}
	return c.chat(ctx, messages)
}

func (c *GigaChatClient) getToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.token != "" && time.Now().Add(60*time.Second).Before(c.expiresAt) {
		return c.token, nil
	}

	body := url.Values{
		"grant_type": {"client_credentials"},
		"scope":      {c.scope},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.authURL, strings.NewReader(body.Encode()))
	if err != nil {
		return "", fmt.Errorf("gigachat oauth request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Basic "+c.basicAuthValue())
	req.Header.Set("RqUID", newUUID())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if isTimeout(err) {
			return "", fmt.Errorf("gigachat oauth: %w: %w", domain.ErrExternalTimeout, err)
		}
		return "", fmt.Errorf("gigachat oauth: %w: %w", domain.ErrExternalUnavailable, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("gigachat oauth read: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("gigachat oauth status %d: %s: %w", resp.StatusCode, string(respBody), domain.ErrExternalUnavailable)
	}

	var oa oauthResponse
	if err := json.Unmarshal(respBody, &oa); err != nil {
		return "", fmt.Errorf("gigachat oauth unmarshal: %w", err)
	}
	if oa.AccessToken == "" {
		return "", fmt.Errorf("gigachat oauth: empty access token: %w", domain.ErrExternalUnavailable)
	}

	c.token = oa.AccessToken
	if oa.ExpiresAt > 0 {
		c.expiresAt = time.Unix(oa.ExpiresAt, 0)
	} else if oa.ExpiresIn > 0 {
		c.expiresAt = time.Now().Add(time.Duration(oa.ExpiresIn) * time.Second)
	} else {
		c.expiresAt = time.Now().Add(30 * time.Minute)
	}
	return c.token, nil
}

func (c *GigaChatClient) invalidateToken() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.token = ""
	c.expiresAt = time.Time{}
}

func (c *GigaChatClient) postChat(ctx context.Context, token string, messages []chatMessage) (*http.Response, error) {
	body := chatRequest{
		Model:    c.model,
		Messages: messages,
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("gigachat marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/chat/completions", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("gigachat request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if isTimeout(err) {
			return nil, fmt.Errorf("gigachat call: %w: %w", domain.ErrExternalTimeout, err)
		}
		return nil, fmt.Errorf("gigachat call: %w: %w", domain.ErrExternalUnavailable, err)
	}
	return resp, nil
}

func (c *GigaChatClient) chat(ctx context.Context, messages []chatMessage) (string, error) {
	token, err := c.getToken(ctx)
	if err != nil {
		return "", err
	}

	resp, err := c.postChat(ctx, token, messages)
	if err != nil {
		return "", err
	}

	if resp.StatusCode == http.StatusUnauthorized {
		resp.Body.Close()
		c.invalidateToken()
		token, err = c.getToken(ctx)
		if err != nil {
			return "", fmt.Errorf("gigachat token renew: %w", err)
		}
		resp, err = c.postChat(ctx, token, messages)
		if err != nil {
			return "", err
		}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("gigachat read: %w", err)
	}

	if resp.StatusCode >= 500 {
		return "", fmt.Errorf("gigachat server error %d: %s: %w", resp.StatusCode, string(respBody), domain.ErrExternalUnavailable)
	}

	var cr chatResponse
	if err := json.Unmarshal(respBody, &cr); err != nil {
		return "", fmt.Errorf("gigachat unmarshal: %w", err)
	}
	if cr.Error != nil {
		return "", fmt.Errorf("gigachat api error: %s: %w", cr.Error.Message, domain.ErrExternalUnavailable)
	}
	if len(cr.Choices) == 0 {
		return "", domain.ErrExternalUnavailable
	}
	return cr.Choices[0].Message.Content, nil
}

// basicAuthValue возвращает значение для заголовка Authorization: Basic.
// Если client_secret — уже готовый Basic-ключ (base64 от "client_id:client_secret"),
// он используется как есть. Иначе значение кодируется стандартно.
func (c *GigaChatClient) basicAuthValue() string {
	if dec, err := base64.StdEncoding.DecodeString(c.clientSecret); err == nil {
		if strings.Contains(string(dec), ":") {
			return c.clientSecret
		}
	}
	return base64.StdEncoding.EncodeToString([]byte(c.clientID + ":" + c.clientSecret))
}

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

var _ domain.LLMClient = (*GigaChatClient)(nil)
