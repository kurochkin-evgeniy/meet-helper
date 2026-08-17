package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"meet-helper/internal/config"
)

type MeetingDTO struct {
	ID            int64  `json:"id"`
	FileName      string `json:"file_name"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
	Summary       string `json:"summary,omitempty"`
	Transcription string `json:"transcription,omitempty"`
}

type StatusDTO struct {
	ID           int64  `json:"id"`
	Status       string `json:"status"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
	ErrorMessage string `json:"error_message,omitempty"`
}

type ChatDTO struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type apiError struct {
	APIError struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (e *apiError) Error() string { return e.APIError.Message }

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewClient(cfg *config.Config) *Client {
	return &Client{
		baseURL: cfg.ServerURL,
		apiKey:  cfg.APIKey,
		httpClient: &http.Client{
			Timeout: cfg.CLITimeout,
		},
	}
}

func do[T any](c *Client, ctx context.Context, method, path string, body io.Reader, contentType string, wantStatus int) (T, error) {
	var zero T
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return zero, err
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	} else if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return zero, err
	}
	defer resp.Body.Close()

	if wantStatus != 0 {
		if resp.StatusCode != wantStatus {
			return zero, readAPIError(resp)
		}
	} else if resp.StatusCode >= 400 {
		return zero, readAPIError(resp)
	}

	if resp.StatusCode == http.StatusNoContent {
		return zero, nil
	}
	var out T
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return zero, err
	}
	return out, nil
}

func readAPIError(resp *http.Response) error {
	var ae apiError
	_ = json.NewDecoder(resp.Body).Decode(&ae)
	if ae.APIError.Message != "" {
		return &ae
	}
	return fmt.Errorf("server error %d", resp.StatusCode)
}

func (c *Client) Register(ctx context.Context, externalID string) (string, int64, error) {
	body, _ := json.Marshal(map[string]string{"external_id": externalID})
	out, err := do[struct {
		APIKey string `json:"api_key"`
		UserID int64  `json:"user_id"`
	}](c, ctx, http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body), "", http.StatusCreated)
	if err != nil {
		return "", 0, err
	}
	return out.APIKey, out.UserID, nil
}

func (c *Client) UploadMeeting(ctx context.Context, filePath string) (int64, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return 0, fmt.Errorf("открыть файл: %w", err)
	}
	defer f.Close()

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return 0, err
	}
	if _, err := io.Copy(fw, f); err != nil {
		return 0, err
	}
	mw.Close()

	out, err := do[struct {
		ID int64 `json:"id"`
	}](c, ctx, http.MethodPost, "/api/v1/meetings", &buf, mw.FormDataContentType(), http.StatusAccepted)
	if err != nil {
		return 0, err
	}
	return out.ID, nil
}

func (c *Client) ListMeetings(ctx context.Context) ([]MeetingDTO, error) {
	return do[[]MeetingDTO](c, ctx, http.MethodGet, "/api/v1/meetings", nil, "", 0)
}

func (c *Client) GetMeeting(ctx context.Context, id int64) (*MeetingDTO, error) {
	out, err := do[MeetingDTO](c, ctx, http.MethodGet, fmt.Sprintf("/api/v1/meetings/%d", id), nil, "", 0)
	return &out, err
}

func (c *Client) GetStatus(ctx context.Context, id int64) (*StatusDTO, error) {
	out, err := do[StatusDTO](c, ctx, http.MethodGet, fmt.Sprintf("/api/v1/meetings/%d/status", id), nil, "", 0)
	return &out, err
}

func (c *Client) Search(ctx context.Context, q string) ([]MeetingDTO, error) {
	return do[[]MeetingDTO](c, ctx, http.MethodGet, "/api/v1/search?q="+url.QueryEscape(q), nil, "", 0)
}

func (c *Client) Chat(ctx context.Context, id int64, question string) (*ChatDTO, error) {
	body, _ := json.Marshal(map[string]string{"question": question})
	out, err := do[ChatDTO](c, ctx, http.MethodPost, fmt.Sprintf("/api/v1/meetings/%d/chat", id), bytes.NewReader(body), "", 0)
	return &out, err
}

func (c *Client) Retry(ctx context.Context, id int64) error {
	_, err := do[struct{}](c, ctx, http.MethodPost, fmt.Sprintf("/api/v1/meetings/%d/retry", id), nil, "", 0)
	return err
}

func (c *Client) Delete(ctx context.Context, id int64) error {
	_, err := do[struct{}](c, ctx, http.MethodDelete, fmt.Sprintf("/api/v1/meetings/%d", id), nil, "", 0)
	return err
}
