package cli

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func TestALoadDoesNotPollStatus(t *testing.T) {
	var statusCalled atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/meetings":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"id":123}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/meetings/123/status":
			statusCalled.Store(true)
			// Сильно замедлим, если вдруг кто-то начнёт поллить.
			time.Sleep(2 * time.Second)
			http.Error(w, "unexpected polling", http.StatusInternalServerError)
		default:
			http.Error(w, "unexpected request", http.StatusNotFound)
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	file := tmp + "/meeting.txt"
	if err := os.WriteFile(file, []byte("test"), 0o644); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	client = &Client{
		baseURL: srv.URL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}

	cmd := newALoadCmd()
	cmd.SetArgs([]string{file})
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	cmd.SetContext(ctx)

	start := time.Now()
	if err := cmd.Execute(); err != nil {
		t.Fatalf("aload execute: %v", err)
	}
	elapsed := time.Since(start)

	if statusCalled.Load() {
		t.Fatalf("expected aload to not call /status")
	}
	// Загружаем в память; при корректном поведении команда не должна ждать обработки.
	if elapsed > 300*time.Millisecond {
		t.Fatalf("expected aload to return quickly, took %s", elapsed)
	}
}
