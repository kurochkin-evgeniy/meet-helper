package worker

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"meet-helper/internal/config"
	"meet-helper/internal/domain"

	"golang.org/x/sync/errgroup"
)

type TaskStorage interface {
	ListPending(ctx context.Context) ([]domain.ProcessingTask, error)
	UpdateStatus(ctx context.Context, meetingID int64, status string) error
	SaveTranscription(ctx context.Context, meetingID int64, text string) error
	SaveSummary(ctx context.Context, meetingID int64, text string) error
	MarkFailed(ctx context.Context, meetingID int64, errMsg string) error
	MarkCompleted(ctx context.Context, meetingID int64) error
	GetTranscription(ctx context.Context, meetingID int64) (*domain.Transcription, error)
	GetMeetingByID(ctx context.Context, meetingID int64) (*domain.Meeting, error)
	UpdateMeetingStatus(ctx context.Context, meetingID int64, status string, errMsg *string) error
}

type Worker struct {
	cfg       *config.Config
	speech    domain.SpeechClient
	llm       domain.LLMClient
	store     TaskStorage
	jobChan   chan int64
	ctx       context.Context
	cancel    context.CancelFunc
	g         *errgroup.Group
	startOnce sync.Once
}

func New(cfg *config.Config, speech domain.SpeechClient, llm domain.LLMClient, store TaskStorage, jobChan chan int64) *Worker {
	return &Worker{
		cfg:     cfg,
		speech:  speech,
		llm:     llm,
		store:   store,
		jobChan: jobChan,
	}
}

func (w *Worker) Start() {
	w.startOnce.Do(func() {
		w.ctx, w.cancel = context.WithCancel(context.Background())
		g, ctx := errgroup.WithContext(w.ctx)
		w.g = g

		g.Go(func() error {
			w.recoverPending(ctx)
			return nil
		})
		g.Go(func() error {
			return w.dispatch(ctx)
		})
	})
}

func (w *Worker) Shutdown() {
	w.cancel()
	_ = w.g.Wait()
	slog.Info("worker: stopped")
}

func (w *Worker) recoverPending(ctx context.Context) {
	tasks, err := w.store.ListPending(ctx)
	if err != nil {
		slog.Error("worker: list pending failed", "error", err)
		return
	}
	for _, t := range tasks {
		select {
		case <-ctx.Done():
			return
		case w.jobChan <- t.MeetingID:
		default:
		}
	}
	slog.Info("worker: recovered pending tasks", "count", len(tasks))
}

func (w *Worker) dispatch(ctx context.Context) error {
	g, gctx := errgroup.WithContext(ctx)
	if limit := w.cfg.WorkerConcurrency; limit > 0 {
		g.SetLimit(limit)
	}

	for {
		select {
		case <-gctx.Done():
			slog.Info("worker: stopping")
			return g.Wait()
		case meetingID, ok := <-w.jobChan:
			if !ok {
				return g.Wait()
			}
			id := meetingID
			g.Go(func() error {
				w.process(id)
				return nil
			})
		}
	}
}

func (w *Worker) process(meetingID int64) {
	ctx, cancel := context.WithTimeout(w.ctx, w.cfg.SpeechTimeout+w.cfg.LLMTimeout+30*time.Second)
	defer cancel()

	meeting, err := w.store.GetMeetingByID(ctx, meetingID)
	if err != nil {
		slog.Error("worker: get meeting failed", "meeting_id", meetingID, "error", err)
		return
	}

	if meeting.Status == string(domain.StatusCreated) {
		_ = w.store.UpdateStatus(ctx, meetingID, string(domain.StatusProcessing))
		_ = w.store.UpdateMeetingStatus(ctx, meetingID, string(domain.StatusProcessing), nil)
	}

	slog.Info("worker: transcribing", "meeting_id", meetingID)
	text, err := w.speech.Transcribe(ctx, meeting.FilePath)
	if err != nil {
		slog.Error("worker: speech failed", "meeting_id", meetingID, "error", err)
		_ = w.store.MarkFailed(ctx, meetingID, fmt.Sprintf("speech: %v", err))
		return
	}
	if err := w.store.SaveTranscription(ctx, meetingID, text); err != nil {
		_ = w.store.MarkFailed(ctx, meetingID, fmt.Sprintf("save transcription: %v", err))
		return
	}

	transcription, err := w.store.GetTranscription(ctx, meetingID)
	if err != nil {
		_ = w.store.MarkFailed(ctx, meetingID, fmt.Sprintf("get transcription: %v", err))
		return
	}
	slog.Info("worker: summarizing", "meeting_id", meetingID)
	summary, err := w.llm.Summarize(ctx, transcription.Text)
	if err != nil {
		slog.Error("worker: llm summarize failed", "meeting_id", meetingID, "error", err)
		_ = w.store.MarkFailed(ctx, meetingID, fmt.Sprintf("llm summarize: %v", err))
		return
	}
	if err := w.store.SaveSummary(ctx, meetingID, summary); err != nil {
		_ = w.store.MarkFailed(ctx, meetingID, fmt.Sprintf("save summary: %v", err))
		return
	}

	_ = w.store.MarkCompleted(ctx, meetingID)
	slog.Info("worker: completed", "meeting_id", meetingID)
}
