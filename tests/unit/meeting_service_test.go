package unit

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"meet-helper/internal/application"
	"meet-helper/internal/domain"
	"meet-helper/tests/unit/mocks"
)

func setupApp(uploadDir string) *application.App {
	meetings := make(map[int64]*domain.Meeting)
	mu := &sync.Mutex{}
	return application.NewWithRepos(
		mocks.NewMockUserRepo(),
		mocks.NewMockMeetingRepoWithMap(meetings, mu),
		mocks.NewMockTaskRepoWithMap(meetings, mu),
		mocks.NewMockQARepo(),
		nil,
		&mocks.MockSpeechClient{},
		&mocks.MockLLMClient{},
		uploadDir,
	)
}

func registerUserID(t *testing.T, app *application.App, externalID string) int64 {
	t.Helper()
	u, err := app.UserService.Register(context.Background(), externalID)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	return u.ID
}

func TestMeetingService_Load(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "test.txt")
	os.WriteFile(f, []byte("test transcript"), 0644)

	app := setupApp(dir)
	userID := registerUserID(t, app, "user1")
	id, err := app.MeetingService.Load(context.Background(), userID, f)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if id == 0 {
		t.Error("expected non-zero meeting id")
	}

	m, _, err := app.MeetingService.Get(context.Background(), userID, id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if m.UserID == 0 {
		t.Error("expected user id")
	}
}

func TestMeetingService_ForbiddenAccess(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "test.txt")
	os.WriteFile(f, []byte("test"), 0644)

	app := setupApp(dir)
	userID := registerUserID(t, app, "user1")
	otherID := registerUserID(t, app, "user2")
	id, _ := app.MeetingService.Load(context.Background(), userID, f)
	_, _, err := app.MeetingService.Get(context.Background(), otherID, id)
	if err != domain.ErrForbidden {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
}

func TestMeetingService_List(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "test1.txt")
	f2 := filepath.Join(dir, "test2.txt")
	os.WriteFile(f1, []byte("content1"), 0644)
	os.WriteFile(f2, []byte("content2"), 0644)

	app := setupApp(dir)
	userID := registerUserID(t, app, "user1")
	app.MeetingService.Load(context.Background(), userID, f1)
	app.MeetingService.Load(context.Background(), userID, f2)

	list, err := app.MeetingService.List(context.Background(), userID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("expected 2 meetings, got %d", len(list))
	}
}

func TestMeetingService_UnsupportedFormat(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "test.png")
	os.WriteFile(f, []byte("image"), 0644)

	app := setupApp(dir)
	userID := registerUserID(t, app, "user1")
	_, err := app.MeetingService.Load(context.Background(), userID, f)
	if err != domain.ErrUnsupportedFormat {
		t.Errorf("expected ErrUnsupportedFormat, got %v", err)
	}
}

func TestMeetingService_FileNotFound(t *testing.T) {
	app := setupApp("/tmp")
	userID := registerUserID(t, app, "user1")
	_, err := app.MeetingService.Load(context.Background(), userID, "/nonexistent/file.txt")
	if err != domain.ErrFileNotFound {
		t.Errorf("expected ErrFileNotFound, got %v", err)
	}
}

func TestMeetingService_Delete(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "test.txt")
	os.WriteFile(f, []byte("delete me"), 0644)

	app := setupApp(dir)
	userID := registerUserID(t, app, "user1")
	id, err := app.MeetingService.Load(context.Background(), userID, f)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	err = app.MeetingService.Delete(context.Background(), userID, id)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}

	_, _, err = app.MeetingService.Get(context.Background(), userID, id)
	if err != domain.ErrNotFound {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestMeetingService_DeleteForbidden(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "test.txt")
	os.WriteFile(f, []byte("content"), 0644)

	app := setupApp(dir)
	userID := registerUserID(t, app, "user1")
	otherID := registerUserID(t, app, "user2")
	id, _ := app.MeetingService.Load(context.Background(), userID, f)

	err := app.MeetingService.Delete(context.Background(), otherID, id)
	if err != domain.ErrNotFound {
		t.Errorf("expected ErrNotFound for other user delete, got %v", err)
	}
}
