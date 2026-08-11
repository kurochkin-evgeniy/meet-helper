// tests/unit/cli_client_test.go
package unit

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"meet-helper/internal/adapters/cli"
	"meet-helper/internal/config"
)

func newFakeServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/auth/register", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"api_key":"k1","user_id":42}`))
	})
	mux.HandleFunc("/api/v1/meetings", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer k1" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusAccepted)
			w.Write([]byte(`{"id":7,"status":"created"}`))
			return
		}
		w.Write([]byte(`[{"id":7,"file_name":"a.txt","status":"completed"}]`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestClientRegister(t *testing.T) {
	srv := newFakeServer(t)
	cfg := &config.Config{ServerURL: srv.URL, CLITimeout: 5 * time.Second}
	c := cli.NewClient(cfg)
	key, userID, err := c.Register(context.Background(), "bob")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if key != "k1" || userID != 42 {
		t.Errorf("got key=%q userID=%d", key, userID)
	}
}

func TestClientUploadAndList(t *testing.T) {
	srv := newFakeServer(t)
	cfg := &config.Config{ServerURL: srv.URL, CLITimeout: 5 * time.Second, APIKey: "k1"}
	c := cli.NewClient(cfg)

	dir := t.TempDir()
	f := filepath.Join(dir, "test.txt")
	os.WriteFile(f, []byte("hello"), 0644)

	id, err := c.UploadMeeting(context.Background(), f)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	if id != 7 {
		t.Errorf("got id %d", id)
	}

	list, err := c.ListMeetings(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].ID != 7 {
		t.Errorf("unexpected list: %+v", list)
	}
}

func TestExecuteAppliesServerAndAPIKeyFlags(t *testing.T) {
	srv := newFakeServer(t)
	cfg := &config.Config{ServerURL: "http://127.0.0.1:1", CLITimeout: 5 * time.Second}
	c := cli.NewClient(cfg)
	root := cli.NewRootCommand(c)
	root.SetArgs([]string{"--server", srv.URL, "--api-key", "k1", "list"})
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	if err := root.Execute(); err != nil {
		t.Fatalf("execute with --server/--api-key: %v", err)
	}
}

func TestSearchEncodesQuery(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[]`))
	}))
	t.Cleanup(srv.Close)
	cfg := &config.Config{ServerURL: srv.URL, CLITimeout: 5 * time.Second}
	c := cli.NewClient(cfg)
	if _, err := c.Search(context.Background(), "сроки встречи"); err != nil {
		t.Fatalf("search: %v", err)
	}
	want := url.Values{"q": {"сроки встречи"}}.Encode()
	if gotQuery != want {
		t.Errorf("query = %q, want %q", gotQuery, want)
	}
}
