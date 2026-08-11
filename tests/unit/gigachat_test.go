package unit

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"meet-helper/internal/adapters/external/llm"
	"meet-helper/internal/config"
)

func newGigaTestClient(t *testing.T, authHandler, chatHandler http.HandlerFunc) (*llm.GigaChatClient, *httptest.Server, *httptest.Server) {
	t.Helper()
	authSrv := httptest.NewServer(authHandler)
	chatSrv := httptest.NewServer(chatHandler)
	cfg := &config.Config{
		GigaChatClientID:     "test-client",
		GigaChatClientSecret: "test-secret",
		GigaChatScope:        "GIGACHAT_API_PERS",
		GigaChatAuthURL:      authSrv.URL,
		GigaChatBaseURL:      chatSrv.URL,
		GigaChatModel:        "GigaChat-Max",
		LLMTimeout:           10 * time.Second,
	}
	client := llm.NewGigaChat(cfg)
	t.Cleanup(authSrv.Close)
	t.Cleanup(chatSrv.Close)
	return client, authSrv, chatSrv
}

func oauthOKHandler(t *testing.T, calls *int32) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(calls, 1)
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Authorization") == "" {
			t.Error("missing Authorization header")
		}
		if r.Header.Get("RqUID") == "" {
			t.Error("missing RqUID header")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"access_token":"tok-1","expires_at":`+fmt.Sprintf("%d", time.Now().Add(time.Hour).Unix())+`}`)
	}
}

func chatOKHandler(t *testing.T, wantToken string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+wantToken {
			t.Errorf("expected Bearer %s, got %q", wantToken, r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"ответ от GigaChat"}}]}`)
	}
}

func TestGigaChatSummarize(t *testing.T) {
	var authCalls int32
	client, _, _ := newGigaTestClient(t, oauthOKHandler(t, &authCalls), chatOKHandler(t, "tok-1"))
	out, err := client.Summarize(context.Background(), "транскрипция встречи")
	if err != nil {
		t.Fatalf("Summarize: %v", err)
	}
	if out != "ответ от GigaChat" {
		t.Errorf("unexpected output: %q", out)
	}
	if atomic.LoadInt32(&authCalls) != 1 {
		t.Errorf("expected 1 oauth call, got %d", authCalls)
	}
}

func TestGigaChatTokenCached(t *testing.T) {
	var authCalls int32
	client, _, _ := newGigaTestClient(t, oauthOKHandler(t, &authCalls), chatOKHandler(t, "tok-1"))
	ctx := context.Background()
	if _, err := client.Summarize(ctx, "first"); err != nil {
		t.Fatalf("first: %v", err)
	}
	if _, err := client.Summarize(ctx, "second"); err != nil {
		t.Fatalf("second: %v", err)
	}
	if atomic.LoadInt32(&authCalls) != 1 {
		t.Errorf("expected oauth called once (cached), got %d", authCalls)
	}
}

func TestGigaChatTokenExpired(t *testing.T) {
	var authCalls int32
	handler := func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&authCalls, 1)
		// expires_at в прошлом → каждый вызов требует новый токен
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"access_token":"tok-x","expires_at":`+fmt.Sprintf("%d", time.Now().Add(-time.Minute).Unix())+`}`)
	}
	client, _, _ := newGigaTestClient(t, handler, chatOKHandler(t, "tok-x"))
	ctx := context.Background()
	if _, err := client.Summarize(ctx, "first"); err != nil {
		t.Fatalf("first: %v", err)
	}
	if _, err := client.Summarize(ctx, "second"); err != nil {
		t.Fatalf("second: %v", err)
	}
	if atomic.LoadInt32(&authCalls) != 2 {
		t.Errorf("expected 2 oauth calls (expired), got %d", authCalls)
	}
}

func TestGigaChatUnauthorizedRetry(t *testing.T) {
	var authCalls int32
	var chatCalls int32
	chatHandler := func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&chatCalls, 1)
		if n == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Header.Get("Authorization") != "Bearer tok-1" {
			t.Errorf("expected Bearer tok-1 on retry, got %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"ok after retry"}}]}`)
	}
	client, _, _ := newGigaTestClient(t, oauthOKHandler(t, &authCalls), chatHandler)
	out, err := client.Summarize(context.Background(), "text")
	if err != nil {
		t.Fatalf("Summarize: %v", err)
	}
	if out != "ok after retry" {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestGigaChatServerError(t *testing.T) {
	var authCalls int32
	chatHandler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `{"error":{"message":"boom"}}`)
	}
	client, _, _ := newGigaTestClient(t, oauthOKHandler(t, &authCalls), chatHandler)
	_, err := client.Summarize(context.Background(), "text")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "server error") {
		t.Errorf("expected server error wrapper, got %v", err)
	}
}

func TestGigaChatAnswer(t *testing.T) {
	var authCalls int32
	client, _, _ := newGigaTestClient(t, oauthOKHandler(t, &authCalls), chatOKHandler(t, "tok-1"))
	out, err := client.Answer(context.Background(), "Какие сроки?", "контекст встречи")
	if err != nil {
		t.Fatalf("Answer: %v", err)
	}
	if out != "ответ от GigaChat" {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestGigaChatOAuthFailure(t *testing.T) {
	// auth endpoint возвращает 401 → ошибка без паники
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}
	client, _, _ := newGigaTestClient(t, handler, chatOKHandler(t, "tok-1"))
	_, err := client.Summarize(context.Background(), "text")
	if err == nil {
		t.Fatal("expected error for bad auth")
	}
	if !strings.Contains(err.Error(), "oauth status 401") {
		t.Errorf("expected oauth status error, got %v", err)
	}
}
