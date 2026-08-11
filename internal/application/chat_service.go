package application

import (
	"context"
	"fmt"
	"log/slog"

	"meet-helper/internal/domain"
)

type ChatService struct {
	meetingRepo domain.MeetingRepository
	taskRepo    domain.TaskRepository
	qaRepo      domain.QARepository
	llm         domain.LLMClient
}

func (s *ChatService) Chat(ctx context.Context, userID, meetingID int64, question string) (*domain.QAHistory, error) {
	m, err := s.meetingRepo.GetByID(ctx, meetingID)
	if err != nil {
		return nil, err
	}
	if m.UserID != userID {
		return nil, domain.ErrForbidden
	}

	transcription, err := s.taskRepo.GetTranscription(ctx, meetingID)
	if err != nil {
		return nil, fmt.Errorf("get transcription: %w", err)
	}

	summary, err := s.taskRepo.GetSummary(ctx, meetingID)
	if err != nil {
		summary = &domain.Summary{}
	}

	contextText := fmt.Sprintf("Транскрипция:\n%s\n\nВыжимка:\n%s", transcription.Text, summary.Text)
	answer, err := s.llm.Answer(ctx, question, contextText)
	if err != nil {
		slog.Error("llm answer failed", "error", err)
		return nil, fmt.Errorf("llm answer: %w", err)
	}

	qa := &domain.QAHistory{
		UserID:    userID,
		MeetingID: meetingID,
		Question:  question,
		Answer:    answer,
	}
	if _, err := s.qaRepo.Create(ctx, qa); err != nil {
		return nil, fmt.Errorf("save qa: %w", err)
	}

	slog.Info("chat answered", "meeting_id", meetingID, "qa_id", qa.ID)
	return qa, nil
}
