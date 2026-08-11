package unit

import (
	"context"
	"testing"
	"time"

	"meet-helper/internal/config"
	"meet-helper/internal/domain"
	"meet-helper/internal/worker"
	"meet-helper/tests/unit/mocks"
)

func TestWorker_Transitions(t *testing.T) {
	store := mocks.NewMockTaskStorage()
	speech := &mocks.MockSpeechClient{Text: "transcription text"}
	llm := &mocks.MockLLMClient{Summary: "summary", Answer_: "answer"}
	cfg := &config.Config{
		WorkerConcurrency: 1,
		SpeechTimeout:     5 * time.Second,
		LLMTimeout:        5 * time.Second,
	}
	jobChan := make(chan int64, 1)
	meeting := &domain.Meeting{ID: 1, Status: string(domain.StatusCreated), FilePath: "test.txt"}
	store.SetMeeting(meeting)
	store.Tasks[1] = &domain.ProcessingTask{MeetingID: 1, Status: string(domain.StatusCreated)}

	w := worker.New(cfg, speech, llm, store, jobChan)
	w.Start()
	jobChan <- 1
	time.Sleep(500 * time.Millisecond)
	w.Shutdown()

	if store.Tasks[1].Status != string(domain.StatusCompleted) {
		t.Errorf("expected completed, got %s", store.Tasks[1].Status)
	}
}

func TestWorker_TransitionsWithProcessing(t *testing.T) {
	store := mocks.NewMockTaskStorage()
	speech := &mocks.MockSpeechClient{Text: "transcription text"}
	llm := &mocks.MockLLMClient{Summary: "summary"}
	cfg := &config.Config{
		WorkerConcurrency: 1,
		SpeechTimeout:     5 * time.Second,
		LLMTimeout:        5 * time.Second,
	}
	jobChan := make(chan int64, 1)
	meeting := &domain.Meeting{ID: 1, Status: string(domain.StatusProcessing), FilePath: "test.txt"}
	store.SetMeeting(meeting)
	store.Tasks[1] = &domain.ProcessingTask{MeetingID: 1, Status: string(domain.StatusProcessing)}

	w := worker.New(cfg, speech, llm, store, jobChan)
	w.Start()
	jobChan <- 1
	time.Sleep(500 * time.Millisecond)
	w.Shutdown()

	if store.Tasks[1].Status != string(domain.StatusCompleted) {
		t.Errorf("expected completed, got %s", store.Tasks[1].Status)
	}
}

func TestWorker_SpeechFailure(t *testing.T) {
	store := mocks.NewMockTaskStorage()
	speech := &mocks.MockSpeechClient{Err: domain.ErrExternalUnavailable}
	llm := &mocks.MockLLMClient{}
	cfg := &config.Config{
		WorkerConcurrency: 1,
		SpeechTimeout:     5 * time.Second,
		LLMTimeout:        5 * time.Second,
	}
	jobChan := make(chan int64, 1)
	meeting := &domain.Meeting{ID: 1, Status: string(domain.StatusCreated), FilePath: "test.txt"}
	store.SetMeeting(meeting)
	store.Tasks[1] = &domain.ProcessingTask{MeetingID: 1, Status: string(domain.StatusCreated)}

	w := worker.New(cfg, speech, llm, store, jobChan)
	w.Start()
	jobChan <- 1
	time.Sleep(500 * time.Millisecond)
	w.Shutdown()

	if store.Tasks[1].Status != string(domain.StatusFailed) {
		t.Errorf("expected failed, got %s", store.Tasks[1].Status)
	}
	if store.Meetings[1].Status != string(domain.StatusFailed) {
		t.Errorf("expected meeting failed, got %s", store.Meetings[1].Status)
	}
}

func TestWorker_LLMFailure(t *testing.T) {
	store := mocks.NewMockTaskStorage()
	speech := &mocks.MockSpeechClient{Text: "transcription"}
	llm := &mocks.MockLLMClient{Err: domain.ErrExternalUnavailable}
	cfg := &config.Config{
		WorkerConcurrency: 1,
		SpeechTimeout:     5 * time.Second,
		LLMTimeout:        5 * time.Second,
	}
	jobChan := make(chan int64, 1)
	meeting := &domain.Meeting{ID: 1, Status: string(domain.StatusCreated), FilePath: "test.txt"}
	store.SetMeeting(meeting)
	store.Tasks[1] = &domain.ProcessingTask{MeetingID: 1, Status: string(domain.StatusCreated)}

	w := worker.New(cfg, speech, llm, store, jobChan)
	w.Start()
	jobChan <- 1
	time.Sleep(500 * time.Millisecond)
	w.Shutdown()

	if store.Tasks[1].Status != string(domain.StatusFailed) {
		t.Errorf("expected failed, got %s", store.Tasks[1].Status)
	}
}

func TestWorker_ListPending(t *testing.T) {
	store := mocks.NewMockTaskStorage()

	store.SetMeeting(&domain.Meeting{ID: 1, Status: string(domain.StatusCreated)})
	store.SetMeeting(&domain.Meeting{ID: 2, Status: string(domain.StatusCreated)})
	store.Tasks[1] = &domain.ProcessingTask{MeetingID: 1, Status: string(domain.StatusCreated)}
	store.Tasks[2] = &domain.ProcessingTask{MeetingID: 2, Status: string(domain.StatusCreated)}

	pending, err := store.ListPending(context.Background())
	if err != nil {
		t.Fatalf("list pending: %v", err)
	}
	if len(pending) != 2 {
		t.Errorf("expected 2 pending, got %d", len(pending))
	}
}

func TestWorker_CtxDoneGraceful(t *testing.T) {
	store := mocks.NewMockTaskStorage()
	speech := &mocks.MockSpeechClient{Text: "transcription"}
	llm := &mocks.MockLLMClient{Summary: "summary"}
	cfg := &config.Config{
		WorkerConcurrency: 1,
		SpeechTimeout:     5 * time.Second,
		LLMTimeout:        5 * time.Second,
	}
	jobChan := make(chan int64, 1)
	store.SetMeeting(&domain.Meeting{ID: 1, Status: string(domain.StatusCreated), FilePath: "test.txt"})
	store.Tasks[1] = &domain.ProcessingTask{MeetingID: 1, Status: string(domain.StatusCreated)}

	w := worker.New(cfg, speech, llm, store, jobChan)
	w.Start()
	w.Shutdown()
}
