// tests/unit/http_handlers_test.go
package unit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	httph "meet-helper/internal/adapters/http"
	"meet-helper/internal/application"
	"meet-helper/internal/config"
	"meet-helper/internal/domain"
	"meet-helper/tests/unit/mocks"
)

func newTestServer(t *testing.T, uploadDir string) (*httptest.Server, *mocks.MockApiKeyRepo, *mocks.MockTaskRepo, *mocks.MockUserRepo) {
	t.Helper()
	meetings := make(map[int64]*domain.Meeting)
	mu := &sync.Mutex{}
	userRepo := mocks.NewMockUserRepo()
	meetingRepo := mocks.NewMockMeetingRepoWithMap(meetings, mu)
	taskRepo := mocks.NewMockTaskRepoWithMap(meetings, mu)
	apiKeyRepo := mocks.NewMockApiKeyRepo()

	app := application.NewWithRepos(userRepo, meetingRepo, taskRepo, mocks.NewMockQARepo(),
		apiKeyRepo, &mocks.MockSpeechClient{}, &mocks.MockLLMClient{}, uploadDir)
	app.ApiKeyRepo = apiKeyRepo

	cfg := &config.Config{MaxUploadSize: 50 << 20}
	srv := httptest.NewServer(httph.NewRouter(app, apiKeyRepo, cfg))
	t.Cleanup(srv.Close)
	return srv, apiKeyRepo, taskRepo, userRepo
}

func registerAndGetKey(t *testing.T, serverURL string) string {
	t.Helper()
	resp, err := http.Post(serverURL+"/api/v1/auth/register",
		"application/json", bytes.NewBufferString(`{"external_id":"bob"}`))
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register: expected 201, got %d", resp.StatusCode)
	}
	var out struct {
		APIKey string `json:"api_key"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode register: %v", err)
	}
	return out.APIKey
}

func uploadMeeting(t *testing.T, serverURL, apiKey string) int64 {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "test.txt")
	fw.Write([]byte("test transcript"))
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, serverURL+"/api/v1/meetings", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("upload: expected 202, got %d", resp.StatusCode)
	}
	var out struct {
		ID int64 `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode upload: %v", err)
	}
	return out.ID
}

func TestRegisterReturnsKey(t *testing.T) {
	srv, repo, _, _ := newTestServer(t, t.TempDir())
	resp, err := http.Post(srv.URL+"/api/v1/auth/register",
		"application/json", bytes.NewBufferString(`{"external_id":"bob"}`))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
	var out struct {
		APIKey string `json:"api_key"`
		UserID int64  `json:"user_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.APIKey == "" {
		t.Error("api_key is empty")
	}
	if out.UserID == 0 {
		t.Error("user_id is zero")
	}
	if len(repo.Keys) != 1 {
		t.Errorf("expected 1 key stored, got %d", len(repo.Keys))
	}
}

func TestRegisterDuplicateReturns409(t *testing.T) {
	srv, repo, _, _ := newTestServer(t, t.TempDir())

	resp, err := http.Post(srv.URL+"/api/v1/auth/register",
		"application/json", bytes.NewBufferString(`{"external_id":"dup"}`))
	if err != nil {
		t.Fatalf("first post: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
	keysAfterFirst := len(repo.Keys)

	resp2, err := http.Post(srv.URL+"/api/v1/auth/register",
		"application/json", bytes.NewBufferString(`{"external_id":"dup"}`))
	if err != nil {
		t.Fatalf("second post: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusConflict {
		t.Errorf("expected 409, got %d", resp2.StatusCode)
	}

	if len(repo.Keys) != keysAfterFirst {
		t.Errorf("expected %d keys, got %d", keysAfterFirst, len(repo.Keys))
	}
}

func TestAuthRequired(t *testing.T) {
	srv, _, _, _ := newTestServer(t, t.TempDir())
	resp, err := http.Get(srv.URL + "/api/v1/meetings")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestAuthWithBadKey(t *testing.T) {
	srv, _, _, _ := newTestServer(t, t.TempDir())
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/meetings", nil)
	req.Header.Set("Authorization", "Bearer wrong-key")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestUploadRequiresAuth(t *testing.T) {
	srv, _, _, _ := newTestServer(t, t.TempDir())
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "test.txt")
	fw.Write([]byte("content"))
	mw.Close()

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/meetings", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestGetDoesNotCreateUsers(t *testing.T) {
	srv, _, _, userRepo := newTestServer(t, t.TempDir())
	key := registerAndGetKey(t, srv.URL)
	meetingID := uploadMeeting(t, srv.URL, key)

	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/meetings/%d", srv.URL, meetingID), nil)
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get: expected 200, got %d", resp.StatusCode)
	}
	if n := len(userRepo.Users); n != 1 {
		t.Errorf("expected 1 user, got %d (read operations must not create phantom users)", n)
	}
}

func TestGetAndListIncludeSummary(t *testing.T) {
	srv, _, taskRepo, _ := newTestServer(t, t.TempDir())
	key := registerAndGetKey(t, srv.URL)
	meetingID := uploadMeeting(t, srv.URL, key)
	taskRepo.Summaries[meetingID] = &domain.Summary{MeetingID: meetingID, Text: "Ключевые сроки: завтра"}

	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/meetings/%d", srv.URL, meetingID), nil)
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	var m struct {
		Summary string `json:"summary"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		t.Fatalf("decode get: %v", err)
	}
	resp.Body.Close()
	if m.Summary != "Ключевые сроки: завтра" {
		t.Errorf("get summary = %q, want %q", m.Summary, "Ключевые сроки: завтра")
	}

	req2, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/meetings", nil)
	req2.Header.Set("Authorization", "Bearer "+key)
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var list []struct {
		Summary string `json:"summary"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	resp2.Body.Close()
	if len(list) != 1 || list[0].Summary != "Ключевые сроки: завтра" {
		t.Errorf("list summary not populated: %+v", list)
	}
}

func TestGetMeetingInvalidIDReturns400(t *testing.T) {
	srv, _, _, _ := newTestServer(t, t.TempDir())
	key := registerAndGetKey(t, srv.URL)
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/meetings/abc", nil)
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid id, got %d", resp.StatusCode)
	}
}
