package speech

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"meet-helper/internal/config"
	"meet-helper/internal/domain"
)

const pollInterval = 2 * time.Second

type SpeechmaticsClient struct {
	baseURL    string
	apiKey     string
	language   string
	model      string
	httpClient *http.Client
	pollEvery  time.Duration
}

func NewSpeechmatics(cfg *config.Config) *SpeechmaticsClient {
	return &SpeechmaticsClient{
		baseURL:  strings.TrimRight(cfg.SpeechmaticsBaseURL, "/"),
		apiKey:   cfg.SpeechmaticsAPIKey,
		language: cfg.SpeechmaticsLanguage,
		model:    cfg.SpeechmaticsModel,
		httpClient: &http.Client{
			// Per-request timeout only; overall job limit is ctx (SpeechTimeout).
			Timeout: 60 * time.Second,
		},
		pollEvery: pollInterval,
	}
}

func (c *SpeechmaticsClient) Transcribe(ctx context.Context, filePath string) (string, error) {
	slog.Info("speechmatics: transcribing", "file", filePath)

	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == ".txt" {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}

	jobID, err := c.createJob(ctx, filePath)
	if err != nil {
		return "", err
	}
	slog.Info("speechmatics: job created", "job_id", jobID)

	if err := c.waitForJob(ctx, jobID); err != nil {
		return "", err
	}

	text, err := c.fetchTranscript(ctx, jobID)
	if err != nil {
		return "", err
	}
	slog.Info("speechmatics: transcript ready", "job_id", jobID, "length", len(text))
	return text, nil
}

type jobConfig struct {
	Type                string              `json:"type"`
	TranscriptionConfig transcriptionConfig `json:"transcription_config"`
}

type transcriptionConfig struct {
	Language    string `json:"language"`
	Model       string `json:"model"`
	Diarization string `json:"diarization"`
}

type createJobResponse struct {
	ID string `json:"id"`
}

type jobStatusResponse struct {
	Job struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	} `json:"job"`
}

func (c *SpeechmaticsClient) createJob(ctx context.Context, filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("speechmatics open file: %w", err)
	}
	defer f.Close()

	var body bytes.Buffer
	w := multipart.NewWriter(&body)

	cfgJSON, err := json.Marshal(jobConfig{
		Type: "transcription",
		TranscriptionConfig: transcriptionConfig{
			Language:    c.language,
			Model:       c.model,
			Diarization: "speaker",
		},
	})
	if err != nil {
		return "", fmt.Errorf("speechmatics marshal config: %w", err)
	}
	if err := w.WriteField("config", string(cfgJSON)); err != nil {
		return "", fmt.Errorf("speechmatics write config: %w", err)
	}

	part, err := w.CreateFormFile("data_file", filepath.Base(filePath))
	if err != nil {
		return "", fmt.Errorf("speechmatics form file: %w", err)
	}
	if _, err := io.Copy(part, f); err != nil {
		return "", fmt.Errorf("speechmatics copy file: %w", err)
	}
	if err := w.Close(); err != nil {
		return "", fmt.Errorf("speechmatics close multipart: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/jobs", &body)
	if err != nil {
		return "", fmt.Errorf("speechmatics create request: %w", err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", mapHTTPError("speechmatics create job", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("speechmatics create job read: %w", err)
	}
	if resp.StatusCode >= 500 {
		return "", fmt.Errorf("speechmatics create job server error %d: %s: %w", resp.StatusCode, string(respBody), domain.ErrExternalUnavailable)
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("speechmatics create job error %d: %s: %w", resp.StatusCode, string(respBody), domain.ErrExternalUnavailable)
	}

	var created createJobResponse
	if err := json.Unmarshal(respBody, &created); err != nil {
		return "", fmt.Errorf("speechmatics create job unmarshal: %w", err)
	}
	if created.ID == "" {
		return "", fmt.Errorf("speechmatics create job: empty id: %w", domain.ErrExternalUnavailable)
	}
	return created.ID, nil
}

func (c *SpeechmaticsClient) waitForJob(ctx context.Context, jobID string) error {
	interval := c.pollEvery
	if interval <= 0 {
		interval = pollInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		status, errMsg, err := c.getJobStatus(ctx, jobID)
		if err != nil {
			return err
		}
		switch status {
		case "done":
			return nil
		case "failed", "rejected":
			if errMsg == "" {
				errMsg = status
			}
			return fmt.Errorf("speechmatics job %s: %s: %w", jobID, errMsg, domain.ErrExternalUnavailable)
		}

		select {
		case <-ctx.Done():
			return mapHTTPError("speechmatics wait", ctx.Err())
		case <-ticker.C:
		}
	}
}

func (c *SpeechmaticsClient) getJobStatus(ctx context.Context, jobID string) (status, errMsg string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/jobs/"+jobID, nil)
	if err != nil {
		return "", "", fmt.Errorf("speechmatics status request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", "", mapHTTPError("speechmatics status", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", fmt.Errorf("speechmatics status read: %w", err)
	}
	if resp.StatusCode >= 500 {
		return "", "", fmt.Errorf("speechmatics status server error %d: %s: %w", resp.StatusCode, string(respBody), domain.ErrExternalUnavailable)
	}
	if resp.StatusCode >= 400 {
		return "", "", fmt.Errorf("speechmatics status error %d: %s: %w", resp.StatusCode, string(respBody), domain.ErrExternalUnavailable)
	}

	var js jobStatusResponse
	if err := json.Unmarshal(respBody, &js); err != nil {
		return "", "", fmt.Errorf("speechmatics status unmarshal: %w", err)
	}
	if len(js.Job.Errors) > 0 {
		errMsg = js.Job.Errors[len(js.Job.Errors)-1].Message
	}
	return js.Job.Status, errMsg, nil
}

func (c *SpeechmaticsClient) fetchTranscript(ctx context.Context, jobID string) (string, error) {
	url := c.baseURL + "/jobs/" + jobID + "/transcript?format=txt"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("speechmatics transcript request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", mapHTTPError("speechmatics transcript", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("speechmatics transcript read: %w", err)
	}
	if resp.StatusCode >= 500 {
		return "", fmt.Errorf("speechmatics transcript server error %d: %s: %w", resp.StatusCode, string(respBody), domain.ErrExternalUnavailable)
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("speechmatics transcript error %d: %s: %w", resp.StatusCode, string(respBody), domain.ErrExternalUnavailable)
	}
	return string(respBody), nil
}

func mapHTTPError(op string, err error) error {
	if err == nil {
		return nil
	}
	if isTimeout(err) {
		return fmt.Errorf("%s: %w: %w", op, domain.ErrExternalTimeout, err)
	}
	return fmt.Errorf("%s: %w: %w", op, domain.ErrExternalUnavailable, err)
}

func isTimeout(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	return false
}

// SetPollInterval overrides job status poll interval (for tests).
func (c *SpeechmaticsClient) SetPollInterval(d time.Duration) {
	c.pollEvery = d
}

var _ domain.SpeechClient = (*SpeechmaticsClient)(nil)
