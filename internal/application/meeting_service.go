package application

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"meet-helper/internal/domain"
)

type MeetingService struct {
	repo      domain.MeetingRepository
	taskRepo  domain.TaskRepository
	jobChan   chan<- int64
	uploadDir string
}

func (s *MeetingService) Load(ctx context.Context, userID int64, filePath string) (int64, error) {
	supported := map[string]bool{
		".txt": true, ".mp3": true, ".ogg": true, ".wav": true,
		".mp4": true, ".m4a": true, ".flac": true, ".aac": true, ".mpeg": true,
	}
	ext := strings.ToLower(filepath.Ext(filePath))
	if !supported[ext] {
		return 0, domain.ErrUnsupportedFormat
	}

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return 0, domain.ErrFileNotFound
	}

	if err := os.MkdirAll(s.uploadDir, 0755); err != nil {
		return 0, fmt.Errorf("create upload dir: %w", err)
	}

	destPath := filepath.Join(s.uploadDir, fmt.Sprintf("%d_%s_%s", userID, time.Now().Format("20060102150405"), filepath.Base(filePath)))
	src, err := os.Open(filePath)
	if err != nil {
		return 0, fmt.Errorf("open source: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(destPath)
	if err != nil {
		return 0, fmt.Errorf("create dest: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return 0, fmt.Errorf("copy file: %w", err)
	}

	meeting := &domain.Meeting{
		UserID:   userID,
		FileName: filepath.Base(filePath),
		FilePath: destPath,
		Status:   string(domain.StatusCreated),
	}
	task := &domain.ProcessingTask{
		Status: string(domain.StatusCreated),
	}

	meetingID, taskID, err := s.taskRepo.CreateWithMeeting(ctx, meeting, task)
	if err != nil {
		os.Remove(destPath)
		return 0, fmt.Errorf("create meeting+task: %w", err)
	}

	s.jobChan <- meetingID
	slog.Info("meeting loaded", "meeting_id", meetingID, "task_id", taskID, "user_id", userID)
	return meetingID, nil
}

func (s *MeetingService) List(ctx context.Context, userID int64) ([]domain.Meeting, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *MeetingService) Get(ctx context.Context, userID, meetingID int64) (*domain.Meeting, *domain.Transcription, error) {
	m, err := s.repo.GetByID(ctx, meetingID)
	if err != nil {
		return nil, nil, err
	}
	if m.UserID != userID {
		return nil, nil, domain.ErrForbidden
	}
	t, _ := s.taskRepo.GetTranscription(ctx, meetingID)
	return m, t, nil
}

func (s *MeetingService) Find(ctx context.Context, userID int64, keyword string) ([]domain.Meeting, error) {
	return s.repo.FindByKeyword(ctx, userID, keyword)
}

func (s *MeetingService) Delete(ctx context.Context, userID, meetingID int64) error {
	return s.repo.Delete(ctx, userID, meetingID)
}
