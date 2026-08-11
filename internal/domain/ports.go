package domain

import (
	"context"
)

type UserRepository interface {
	Create(ctx context.Context, externalID string) (*User, error)
	GetByExternalID(ctx context.Context, externalID string) (*User, error)
	GetByID(ctx context.Context, id int64) (*User, error)
}

type ApiKeyRepository interface {
	Create(ctx context.Context, userID int64, keyHash string) error
	GetUserIDByKey(ctx context.Context, keyHash string) (int64, error)
}

type MeetingRepository interface {
	Create(ctx context.Context, meeting *Meeting) (int64, error)
	GetByID(ctx context.Context, meetingID int64) (*Meeting, error)
	ListByUser(ctx context.Context, userID int64) ([]Meeting, error)
	FindByKeyword(ctx context.Context, userID int64, keyword string) ([]Meeting, error)
	UpdateStatus(ctx context.Context, meetingID int64, status string, errMsg *string) error
	Delete(ctx context.Context, userID, meetingID int64) error
}

type TaskRepository interface {
	Create(ctx context.Context, task *ProcessingTask) (int64, error)
	CreateWithMeeting(ctx context.Context, meeting *Meeting, task *ProcessingTask) (int64, int64, error)
	GetByMeetingID(ctx context.Context, meetingID int64) (*ProcessingTask, error)
	UpdateStatus(ctx context.Context, meetingID int64, status string) error
	ListPending(ctx context.Context) ([]ProcessingTask, error)
	GetTranscription(ctx context.Context, meetingID int64) (*Transcription, error)
	GetSummary(ctx context.Context, meetingID int64) (*Summary, error)
	GetMeetingByID(ctx context.Context, meetingID int64) (*Meeting, error)
	UpdateMeetingStatus(ctx context.Context, meetingID int64, status string, errMsg *string) error
}

type TranscriptionRepository interface {
	Create(ctx context.Context, t *Transcription) (int64, error)
	SaveWithStatus(ctx context.Context, meetingID int64, text string) error
	GetByMeetingID(ctx context.Context, meetingID int64) (*Transcription, error)
}

type SummaryRepository interface {
	Create(ctx context.Context, s *Summary) (int64, error)
	SaveWithStatus(ctx context.Context, meetingID int64, text string) error
	GetByMeetingID(ctx context.Context, meetingID int64) (*Summary, error)
}

type QARepository interface {
	Create(ctx context.Context, qa *QAHistory) (int64, error)
	DeleteByMeetingID(ctx context.Context, meetingID int64) error
}

type SpeechClient interface {
	Transcribe(ctx context.Context, filePath string) (string, error)
}

type LLMClient interface {
	Summarize(ctx context.Context, transcription string) (string, error)
	Answer(ctx context.Context, question, contextText string) (string, error)
}
