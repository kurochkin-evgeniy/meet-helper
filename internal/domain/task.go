package domain

import "time"

type TaskStatus string

const (
	StatusCreated     TaskStatus = "created"
	StatusProcessing  TaskStatus = "processing"
	StatusTranscribed TaskStatus = "transcribed"
	StatusSummarized  TaskStatus = "summarized"
	StatusCompleted   TaskStatus = "completed"
	StatusFailed      TaskStatus = "failed"
)

var validTransitions = map[TaskStatus][]TaskStatus{
	StatusCreated:     {StatusProcessing, StatusFailed},
	StatusProcessing:  {StatusTranscribed, StatusFailed},
	StatusTranscribed: {StatusSummarized, StatusFailed},
	StatusSummarized:  {StatusCompleted, StatusFailed},
	StatusCompleted:   {},
	StatusFailed:      {StatusCreated},
}

func (ts TaskStatus) IsValidTransition(next TaskStatus) bool {
	for _, allowed := range validTransitions[ts] {
		if allowed == next {
			return true
		}
	}
	return false
}

func (ts TaskStatus) IsTerminal() bool {
	return ts == StatusCompleted || ts == StatusFailed
}

type ProcessingTask struct {
	ID        int64
	MeetingID int64
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}
