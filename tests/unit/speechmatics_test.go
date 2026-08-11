package unit

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"meet-helper/internal/adapters/external/speech"
	"meet-helper/internal/config"
	"meet-helper/internal/domain"
)

func TestSpeechmatics_TxtBypassesAPI(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "meeting.txt")
	if err := os.WriteFile(path, []byte("hello transcript"), 0644); err != nil {
		t.Fatal(err)
	}

	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		t.Error("unexpected HTTP call for .txt")
	}))
	defer srv.Close()

	client := speech.NewSpeechmatics(&config.Config{
		SpeechmaticsAPIKey:   "key",
		SpeechmaticsBaseURL:  srv.URL,
		SpeechmaticsLanguage: "ru",
		SpeechmaticsModel:    "enhanced",
	})

	text, err := client.Transcribe(context.Background(), path)
	if err != nil {
		t.Fatalf("Transcribe: %v", err)
	}
	if text != "hello transcript" {
		t.Fatalf("got %q", text)
	}
	if called {
		t.Fatal("API should not be called for .txt")
	}
}

func TestSpeechmatics_HappyPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "audio.wav")
	if err := os.WriteFile(path, []byte("RIFF"), 0644); err != nil {
		t.Fatal(err)
	}

	var polls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer test-key" {
			t.Errorf("unexpected auth: %s", auth)
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/jobs":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("multipart: %v", err)
			}
			cfg := r.FormValue("config")
			if !strings.Contains(cfg, `"language":"ru"`) || !strings.Contains(cfg, `"diarization":"speaker"`) {
				t.Errorf("unexpected config: %s", cfg)
			}
			f, _, err := r.FormFile("data_file")
			if err != nil {
				t.Errorf("data_file: %v", err)
			} else {
				io.Copy(io.Discard, f)
				f.Close()
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"job-1"}`))

		case r.Method == http.MethodGet && r.URL.Path == "/jobs/job-1":
			n := polls.Add(1)
			status := "running"
			if n >= 2 {
				status = "done"
			}
			_, _ = w.Write([]byte(`{"job":{"id":"job-1","status":"` + status + `"}}`))

		case r.Method == http.MethodGet && r.URL.Path == "/jobs/job-1/transcript":
			if r.URL.Query().Get("format") != "txt" {
				t.Errorf("expected format=txt, got %q", r.URL.Query().Get("format"))
			}
			_, _ = w.Write([]byte("S1: Привет\nS2: Здравствуйте"))

		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := speech.NewSpeechmatics(&config.Config{
		SpeechmaticsAPIKey:   "test-key",
		SpeechmaticsBaseURL:  srv.URL,
		SpeechmaticsLanguage: "ru",
		SpeechmaticsModel:    "enhanced",
	})
	client.SetPollInterval(5 * time.Millisecond)

	text, err := client.Transcribe(context.Background(), path)
	if err != nil {
		t.Fatalf("Transcribe: %v", err)
	}
	want := "S1: Привет\nS2: Здравствуйте"
	if text != want {
		t.Fatalf("got %q, want %q", text, want)
	}
	if polls.Load() < 2 {
		t.Fatalf("expected at least 2 polls, got %d", polls.Load())
	}
}

func TestSpeechmatics_JobFailed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "audio.mp3")
	if err := os.WriteFile(path, []byte("audio"), 0644); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/jobs":
			_, _ = w.Write([]byte(`{"id":"job-fail"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/jobs/job-fail":
			_, _ = w.Write([]byte(`{"job":{"id":"job-fail","status":"failed","errors":[{"message":"bad audio"}]}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := speech.NewSpeechmatics(&config.Config{
		SpeechmaticsAPIKey:  "key",
		SpeechmaticsBaseURL: srv.URL,
	})

	_, err := client.Transcribe(context.Background(), path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, domain.ErrExternalUnavailable) {
		t.Fatalf("expected ErrExternalUnavailable, got %v", err)
	}
	if !strings.Contains(err.Error(), "bad audio") {
		t.Fatalf("error should mention reason: %v", err)
	}
}

func TestSpeechmatics_ContextTimeout(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "audio.ogg")
	if err := os.WriteFile(path, []byte("audio"), 0644); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/jobs":
			_, _ = w.Write([]byte(`{"id":"job-slow"}`))
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/jobs/"):
			_, _ = w.Write([]byte(`{"job":{"id":"job-slow","status":"running"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := speech.NewSpeechmatics(&config.Config{
		SpeechmaticsAPIKey:  "key",
		SpeechmaticsBaseURL: srv.URL,
	})
	client.SetPollInterval(5 * time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := client.Transcribe(ctx, path)
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !errors.Is(err, domain.ErrExternalTimeout) && !errors.Is(err, context.DeadlineExceeded) {
		// wait maps ctx.Err() through mapHTTPError → ErrExternalTimeout when DeadlineExceeded
		t.Fatalf("expected timeout-related error, got %v", err)
	}
}

func TestFactory_Speechmatics(t *testing.T) {
	c := speech.New(&config.Config{SpeechProvider: "speechmatics", SpeechmaticsBaseURL: "http://example"})
	if _, ok := c.(*speech.SpeechmaticsClient); !ok {
		t.Fatalf("expected *SpeechmaticsClient, got %T", c)
	}
}

func TestFactory_MockDefault(t *testing.T) {
	c := speech.New(&config.Config{SpeechProvider: "mock"})
	if c == nil {
		t.Fatal("nil client")
	}
	if _, ok := c.(*speech.SpeechmaticsClient); ok {
		t.Fatal("did not expect SpeechmaticsClient for mock")
	}
}
