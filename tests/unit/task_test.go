package unit

import (
	"testing"

	"meet-helper/internal/domain"
)

func TestTaskStatusTransitions(t *testing.T) {
	tests := []struct {
		current domain.TaskStatus
		next    domain.TaskStatus
		valid   bool
	}{
		{domain.StatusCreated, domain.StatusProcessing, true},
		{domain.StatusCreated, domain.StatusFailed, true},
		{domain.StatusCreated, domain.StatusCompleted, false},
		{domain.StatusProcessing, domain.StatusTranscribed, true},
		{domain.StatusProcessing, domain.StatusFailed, true},
		{domain.StatusProcessing, domain.StatusSummarized, false},
		{domain.StatusTranscribed, domain.StatusSummarized, true},
		{domain.StatusTranscribed, domain.StatusFailed, true},
		{domain.StatusTranscribed, domain.StatusProcessing, false},
		{domain.StatusSummarized, domain.StatusCompleted, true},
		{domain.StatusSummarized, domain.StatusFailed, true},
		{domain.StatusSummarized, domain.StatusProcessing, false},
		{domain.StatusCompleted, domain.StatusCreated, false},
		{domain.StatusCompleted, domain.StatusProcessing, false},
		{domain.StatusFailed, domain.StatusCreated, true},
		{domain.StatusFailed, domain.StatusProcessing, false},
	}
	for _, tt := range tests {
		got := tt.current.IsValidTransition(tt.next)
		if got != tt.valid {
			t.Errorf("%s -> %s: got %v, want %v", tt.current, tt.next, got, tt.valid)
		}
	}
}

func TestTaskStatusTerminal(t *testing.T) {
	if !domain.StatusCompleted.IsTerminal() {
		t.Error("completed should be terminal")
	}
	if !domain.StatusFailed.IsTerminal() {
		t.Error("failed should be terminal")
	}
	if domain.StatusProcessing.IsTerminal() {
		t.Error("processing should not be terminal")
	}
	if domain.StatusCreated.IsTerminal() {
		t.Error("created should not be terminal")
	}
}
