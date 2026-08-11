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

func (c *Client) do(ctx context.Context, method, path string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var ae apiError
		_ = json.NewDecoder(resp.Body).Decode(&ae)
		if ae.APIError.Message != "" {
			return &ae
		}
		return fmt.Errorf("server error %d", resp.StatusCode)
	}

	if out == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) Register(ctx context.Context, externalID string) (string, int64, error) {
	body, _ := json.Marshal(map[string]string{"external_id": externalID})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/auth/register", bytes.NewReader(body))
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		var ae apiError
		_ = json.NewDecoder(resp.Body).Decode(&ae)
		if ae.APIError.Message != "" {
			return "", 0, &ae
		}
		return "", 0, fmt.Errorf("server error %d", resp.StatusCode)
	}
	var out struct {
		APIKey string `json:"api_key"`
		UserID int64  `json:"user_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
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

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/meetings", &buf)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		var ae apiError
		_ = json.NewDecoder(resp.Body).Decode(&ae)
		if ae.APIError.Message != "" {
			return 0, &ae
		}
		return 0, fmt.Errorf("server error %d", resp.StatusCode)
	}
	var out struct {
		ID int64 `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, err
	}
	return out.ID, nil
}

func (c *Client) ListMeetings(ctx context.Context) ([]MeetingDTO, error) {
	var out []MeetingDTO
	err := c.do(ctx, http.MethodGet, "/api/v1/meetings", nil, &out)
	return out, err
}

func (c *Client) GetMeeting(ctx context.Context, id int64) (*MeetingDTO, error) {
	var out MeetingDTO
	err := c.do(ctx, http.MethodGet, fmt.Sprintf("/api/v1/meetings/%d", id), nil, &out)
	return &out, err
}

func (c *Client) GetStatus(ctx context.Context, id int64) (*StatusDTO, error) {
	var out StatusDTO
	err := c.do(ctx, http.MethodGet, fmt.Sprintf("/api/v1/meetings/%d/status", id), nil, &out)
	return &out, err
}

func (c *Client) Search(ctx context.Context, q string) ([]MeetingDTO, error) {
	var out []MeetingDTO
	err := c.do(ctx, http.MethodGet, "/api/v1/search?q="+url.QueryEscape(q), nil, &out)
	return out, err
}

func (c *Client) Chat(ctx context.Context, id int64, question string) (*ChatDTO, error) {
	body, _ := json.Marshal(map[string]string{"question": question})
	var out ChatDTO
	err := c.do(ctx, http.MethodPost, fmt.Sprintf("/api/v1/meetings/%d/chat", id), bytes.NewReader(body), &out)
	return &out, err
}

func (c *Client) Retry(ctx context.Context, id int64) error {
	return c.do(ctx, http.MethodPost, fmt.Sprintf("/api/v1/meetings/%d/retry", id), nil, nil)
}

func (c *Client) Delete(ctx context.Context, id int64) error {
	return c.do(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/meetings/%d", id), nil, nil)
}
