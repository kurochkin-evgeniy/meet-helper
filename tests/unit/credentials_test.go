// tests/unit/credentials_test.go
package unit

import (
	"os"
	"path/filepath"
	"testing"

	"meet-helper/internal/adapters/cli"
)

func TestCredentialsRoundtrip(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	path := filepath.Join(filepath.Dir(exe), ".meet-cli.json")
	_ = os.Remove(path)
	t.Cleanup(func() { _ = os.Remove(path) })

	want := cli.Credentials{ServerURL: "http://localhost:8080", APIKey: "key-123", UserID: 42}
	if err := cli.SaveCredentialsForTest(want); err != nil {
		t.Fatalf("save: %v", err)
	}

	got, err := cli.LoadCredentialsForTest()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got == nil {
		t.Fatal("expected credentials, got nil")
	}
	if *got != want {
		t.Errorf("got %+v, want %+v", *got, want)
	}

	// файл создан с правами 0600
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("expected 0600, got %o", perm)
	}
}

func TestLoadCredentialsMissingFile(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	path := filepath.Join(filepath.Dir(exe), ".meet-cli.json")
	_ = os.Remove(path)
	t.Cleanup(func() { _ = os.Remove(path) })

	got, err := cli.LoadCredentialsForTest()
	if err != nil {
		t.Fatalf("load missing: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil for missing file, got %+v", got)
	}
}

func TestCredPath(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	want := filepath.Join(filepath.Dir(exe), ".meet-cli.json")
	got, err := cli.CredPathForTest()
	if err != nil {
		t.Fatalf("credPath: %v", err)
	}
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
