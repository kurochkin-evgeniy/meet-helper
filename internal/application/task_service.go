package application

import (
	"context"
	"log/slog"

	"meet-helper/internal/domain"
)

type TaskService struct {
	taskRepo    domain.TaskRepository
	meetingRepo domain.MeetingRepository
	jobChan     chan<- int64
}

func (s *TaskService) Status(ctx context.Context, userID, meetingID int64) (*domain.Meeting, *domain.ProcessingTask, error) {
	m, err := s.meetingRepo.GetByID(ctx, meetingID)
	if err != nil {
		return nil, nil, err
	}
	if m.UserID != userID {
		return nil, nil, domain.ErrForbidden
	}
	t, err := s.taskRepo.GetByMeetingID(ctx, meetingID)
	if err != nil {
		return m, nil, err
	}
	return m, t, nil
}

func (s *TaskService) Retry(ctx context.Context, userID, meetingID int64) error {
	t, err := s.taskRepo.GetByMeetingID(ctx, meetingID)
	if err != nil {
		return err
	}
	if t.Status != string(domain.StatusFailed) {
		return domain.ErrCannotRetry
	}

	m, err := s.meetingRepo.GetByID(ctx, meetingID)
	if err != nil {
		return err
	}
	if m.UserID != userID {
		return domain.ErrForbidden
	}

	if err := s.taskRepo.UpdateStatus(ctx, meetingID, string(domain.StatusCreated)); err != nil {
		return err
	}
	if err := s.meetingRepo.UpdateStatus(ctx, meetingID, string(domain.StatusCreated), nil); err != nil {
		return err
	}
	s.jobChan <- meetingID
	slog.Info("retry queued", "meeting_id", meetingID)
	return nil
}
