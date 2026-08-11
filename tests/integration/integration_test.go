//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"meet-helper/internal/adapters/external/llm"
	"meet-helper/internal/adapters/external/speechmock"
	httph "meet-helper/internal/adapters/http"
	"meet-helper/internal/adapters/pg"
	"meet-helper/internal/application"
	"meet-helper/internal/config"
	"meet-helper/internal/domain"
	"meet-helper/tests/integration/testutil"
)

func TestFullProcessingCycle(t *testing.T) {
	ctx := context.Background()
	pool, cleanup, err := testutil.SetupPostgres(ctx)
	if err != nil {
		t.Fatalf("setup postgres: %v", err)
	}
	defer cleanup()

	cfg := &config.Config{
		SpeechProvider:    "mock",
		LLMProvider:       "mock",
		WorkerConcurrency: 1,
		UploadDir:         t.TempDir(),
		SpeechTimeout:     10 * time.Second,
		LLMTimeout:        10 * time.Second,
	}
	_ = os.MkdirAll(cfg.UploadDir, 0755)

	speech := speechmock.New()
	llmClient := llm.NewMock()
	app := application.New(cfg, pool, speech, llmClient)
	app.StartWorker()
	defer app.Shutdown()

	txtFile := filepath.Join(cfg.UploadDir, "test_meeting.txt")
	_ = os.WriteFile(txtFile, []byte("Тестовая транскрипция: обсуждались сроки и задачи."), 0644)

	user1, err := app.UserService.Register(ctx, "test_user_1")
	if err != nil {
		t.Fatalf("register user1: %v", err)
	}
	user2, err := app.UserService.Register(ctx, "test_user_2")
	if err != nil {
		t.Fatalf("register user2: %v", err)
	}

	meetingID, err := app.MeetingService.Load(ctx, user1.ID, txtFile)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	time.Sleep(2 * time.Second)

	_, task, err := app.TaskService.Status(ctx, user1.ID, meetingID)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if task.Status != string(domain.StatusCompleted) {
		t.Errorf("expected completed, got %s", task.Status)
	}

	_, tr, err := app.MeetingService.Get(ctx, user1.ID, meetingID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if tr == nil {
		t.Fatal("transcription is nil")
	}
	if tr.Text == "" {
		t.Error("transcription text is empty")
	}

	meetings, err := app.MeetingService.Find(ctx, user1.ID, "сроки")
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if len(meetings) == 0 {
		t.Error("find returned no results")
	}

	meetings2, err := app.MeetingService.Find(ctx, user2.ID, "сроки")
	if err != nil {
		t.Fatalf("find user2: %v", err)
	}
	if len(meetings2) != 0 {
		t.Error("user2 should not see user1's meetings")
	}

	qa, err := app.ChatService.Chat(ctx, user1.ID, meetingID, "Какие сроки?")
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	if qa.Answer == "" {
		t.Error("chat answer is empty")
	}

	err = app.MeetingService.Delete(ctx, user1.ID, meetingID)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	_, _, err = app.MeetingService.Get(ctx, user1.ID, meetingID)
	if err != domain.ErrNotFound {
		t.Errorf("expected not found after delete, got %v", err)
	}
}

func TestProcessingError(t *testing.T) {
	ctx := context.Background()
	pool, cleanup, err := testutil.SetupPostgres(ctx)
	if err != nil {
		t.Fatalf("setup postgres: %v", err)
	}
	defer cleanup()

	cfg := &config.Config{
		SpeechProvider:    "mock",
		LLMProvider:       "mock",
		WorkerConcurrency: 1,
		UploadDir:         t.TempDir(),
		SpeechTimeout:     10 * time.Second,
		LLMTimeout:        10 * time.Second,
	}

	speech := speechmock.New()
	llmClient := llm.NewMock()
	app := application.New(cfg, pool, speech, llmClient)
	app.StartWorker()
	defer app.Shutdown()

	user, err := app.UserService.Register(ctx, "test_user_1")
	if err != nil {
		t.Fatalf("register user1: %v", err)
	}

	_, err = app.MeetingService.Load(ctx, user.ID, "/nonexistent/file.mp3")
	if err != domain.ErrFileNotFound {
		t.Errorf("expected ErrFileNotFound, got %v", err)
	}

	err = app.TaskService.Retry(ctx, user.ID, 999)
	if err != domain.ErrNotFound {
		t.Errorf("expected ErrNotFound for nonexistent meeting, got %v", err)
	}
}

func TestRESTFlow(t *testing.T) {
	ctx := context.Background()
	pool, cleanup, err := testutil.SetupPostgres(ctx)
	if err != nil {
		t.Fatalf("setup postgres: %v", err)
	}
	defer cleanup()

	cfg := &config.Config{
		SpeechProvider:    "mock",
		LLMProvider:       "mock",
		WorkerConcurrency: 1,
		UploadDir:         t.TempDir(),
		SpeechTimeout:     10 * time.Second,
		LLMTimeout:        10 * time.Second,
		MaxUploadSize:     50 << 20,
	}
	_ = os.MkdirAll(cfg.UploadDir, 0755)

	app := application.New(cfg, pool, speechmock.New(), llm.NewMock())
	app.StartWorker()
	defer app.Shutdown()

	apiKeyRepo := pg.NewApiKeyRepo(pool)
	srv := httptest.NewServer(httph.NewRouter(app, apiKeyRepo, cfg))
	defer srv.Close()

	code, body := doRequest(t, http.MethodPost, srv.URL+"/api/v1/auth/register", "",
		bytes.NewBufferString(`{"external_id":"rest_user_1"}`), "application/json")
	if code != http.StatusCreated {
		t.Fatalf("register: expected 201, got %d: %s", code, body)
	}
	var reg struct {
		APIKey string `json:"api_key"`
		UserID int64  `json:"user_id"`
	}
	if err := json.Unmarshal(body, &reg); err != nil {
		t.Fatalf("decode register: %v", err)
	}
	if reg.APIKey == "" {
		t.Fatal("api_key is empty")
	}
	key1 := reg.APIKey

	dupCode, dupBody := doRequest(t, http.MethodPost, srv.URL+"/api/v1/auth/register", "",
		bytes.NewBufferString(`{"external_id":"rest_user_1"}`), "application/json")
	if dupCode != http.StatusConflict {
		t.Errorf("expected 409 on duplicate register, got %d: %s", dupCode, dupBody)
	}

	bodyBuf, ctype := buildMultipart(t, "file", "meeting.txt", "Тестовая транскрипция: обсуждались сроки и задачи.")
	code, body = doRequest(t, http.MethodPost, srv.URL+"/api/v1/meetings", key1, bodyBuf, ctype)
	if code != http.StatusAccepted {
		t.Fatalf("upload: expected 202, got %d: %s", code, body)
	}
	var up struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(body, &up); err != nil {
		t.Fatalf("decode upload: %v", err)
	}
	if up.ID == 0 {
		t.Fatal("meeting id is zero")
	}
	meetingID := up.ID

	if status := pollStatus(t, srv.URL, key1, meetingID); status != string(domain.StatusCompleted) {
		t.Fatalf("expected completed, got %s", status)
	}

	code, body = doRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/meetings/%d", srv.URL, meetingID), key1, nil, "")
	if code != http.StatusOK {
		t.Fatalf("get: expected 200, got %d: %s", code, body)
	}
	var m struct {
		Transcription string `json:"transcription"`
	}
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("decode get: %v", err)
	}
	if m.Transcription == "" {
		t.Error("transcription is empty in get response")
	}

	code, body = doRequest(t, http.MethodGet, srv.URL+"/api/v1/search?q="+url.QueryEscape("сроки"), key1, nil, "")
	if code != http.StatusOK {
		t.Fatalf("search: expected 200, got %d: %s", code, body)
	}
	var results []struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(body, &results); err != nil {
		t.Fatalf("decode search: %v", err)
	}
	found := false
	for _, r := range results {
		if r.ID == meetingID {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("search did not find meeting %d", meetingID)
	}

	code, body = doRequest(t, http.MethodPost, fmt.Sprintf("%s/api/v1/meetings/%d/chat", srv.URL, meetingID), key1,
		bytes.NewBufferString(`{"question":"Какие сроки?"}`), "application/json")
	if code != http.StatusOK {
		t.Fatalf("chat: expected 200, got %d: %s", code, body)
	}
	var chatResp struct {
		Answer string `json:"answer"`
	}
	if err := json.Unmarshal(body, &chatResp); err != nil {
		t.Fatalf("decode chat: %v", err)
	}
	if chatResp.Answer == "" {
		t.Error("chat answer is empty")
	}

	code, body = doRequest(t, http.MethodPost, srv.URL+"/api/v1/auth/register", "",
		bytes.NewBufferString(`{"external_id":"rest_user_2"}`), "application/json")
	if code != http.StatusCreated {
		t.Fatalf("register user2: expected 201, got %d: %s", code, body)
	}
	var reg2 struct {
		APIKey string `json:"api_key"`
	}
	if err := json.Unmarshal(body, &reg2); err != nil {
		t.Fatalf("decode register user2: %v", err)
	}
	if reg2.APIKey == key1 {
		t.Error("user2 got the same api key as user1")
	}

	code, body = doRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/meetings/%d", srv.URL, meetingID), reg2.APIKey, nil, "")
	if code != http.StatusForbidden {
		t.Errorf("user2 get: expected 403, got %d: %s", code, body)
	}
}

func buildMultipart(t *testing.T, field, filename, content string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile(field, filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := fw.Write([]byte(content)); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	return &buf, mw.FormDataContentType()
}

func doRequest(t *testing.T, method, url, apiKey string, body io.Reader, contentType string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do %s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp.StatusCode, data
}

func pollStatus(t *testing.T, srvURL, apiKey string, meetingID int64) string {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	path := fmt.Sprintf("%s/api/v1/meetings/%d/status", srvURL, meetingID)
	for {
		code, body := doRequest(t, http.MethodGet, path, apiKey, nil, "")
		if code != http.StatusOK {
			t.Fatalf("status: expected 200, got %d: %s", code, body)
		}
		var out struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal(body, &out); err != nil {
			t.Fatalf("decode status: %v", err)
		}
		switch out.Status {
		case string(domain.StatusCompleted):
			return out.Status
		case string(domain.StatusFailed):
			t.Fatalf("meeting processing failed: %s", body)
		}
		if time.Now().After(deadline) {
			t.Fatalf("timeout waiting for completion, last status %s", out.Status)
		}
		time.Sleep(250 * time.Millisecond)
	}
}
