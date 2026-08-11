package pg

import (
	"context"
	"log/slog"
	"meet-helper/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepo struct {
	pool    *pgxpool.Pool
	meetRepo *MeetingRepo
}

func NewTaskRepo(pool *pgxpool.Pool, meetRepo *MeetingRepo) *TaskRepo {
	return &TaskRepo{pool: pool, meetRepo: meetRepo}
}

func (r *TaskRepo) Create(ctx context.Context, t *domain.ProcessingTask) (int64, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO processing_tasks (meeting_id, status) VALUES ($1, $2) RETURNING id`,
		t.MeetingID, t.Status,
	).Scan(&t.ID)
	return t.ID, err
}

func (r *TaskRepo) CreateWithMeeting(ctx context.Context, meeting *domain.Meeting, task *domain.ProcessingTask) (int64, int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(ctx)

	meetingID, err := r.meetRepo.CreateTx(ctx, tx, meeting)
	if err != nil {
		return 0, 0, err
	}
	task.MeetingID = meetingID

	err = tx.QueryRow(ctx,
		`INSERT INTO processing_tasks (meeting_id, status) VALUES ($1, $2) RETURNING id`,
		task.MeetingID, task.Status,
	).Scan(&task.ID)
	if err != nil {
		return 0, 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, 0, err
	}
	return meetingID, task.ID, nil
}

func (r *TaskRepo) GetByMeetingID(ctx context.Context, meetingID int64) (*domain.ProcessingTask, error) {
	t := &domain.ProcessingTask{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, meeting_id, status, created_at, updated_at
		 FROM processing_tasks WHERE meeting_id = $1`, meetingID,
	).Scan(&t.ID, &t.MeetingID, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return t, nil
}

func (r *TaskRepo) UpdateStatus(ctx context.Context, meetingID int64, status string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE processing_tasks SET status = $1, updated_at = now()
		 WHERE meeting_id = $2`, status, meetingID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *TaskRepo) ListPending(ctx context.Context) ([]domain.ProcessingTask, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, meeting_id, status, created_at, updated_at
		 FROM processing_tasks
		 WHERE status IN ('created', 'processing', 'transcribed', 'summarized')
		 ORDER BY created_at ASC`)
	if err != nil {
		slog.Error("ListPending failed", "error", err)
		return nil, err
	}
	defer rows.Close()

	var tasks []domain.ProcessingTask
	for rows.Next() {
		var t domain.ProcessingTask
		if err := rows.Scan(&t.ID, &t.MeetingID, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (r *TaskRepo) SaveTranscription(ctx context.Context, meetingID int64, text string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO transcriptions (meeting_id, text) VALUES ($1, $2)
		 ON CONFLICT (meeting_id) DO UPDATE SET text = $2`, meetingID, text)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx,
		`UPDATE processing_tasks SET status = 'transcribed', updated_at = now()
		 WHERE meeting_id = $1`, meetingID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx,
		`UPDATE meetings SET status = 'transcribed', updated_at = now()
		 WHERE id = $1`, meetingID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *TaskRepo) SaveSummary(ctx context.Context, meetingID int64, text string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO summaries (meeting_id, text) VALUES ($1, $2)
		 ON CONFLICT (meeting_id) DO UPDATE SET text = $2`, meetingID, text)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx,
		`UPDATE processing_tasks SET status = 'summarized', updated_at = now()
		 WHERE meeting_id = $1`, meetingID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx,
		`UPDATE meetings SET status = 'summarized', updated_at = now()
		 WHERE id = $1`, meetingID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *TaskRepo) GetTranscription(ctx context.Context, meetingID int64) (*domain.Transcription, error) {
	t := &domain.Transcription{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, meeting_id, text, created_at FROM transcriptions WHERE meeting_id = $1`,
		meetingID,
	).Scan(&t.ID, &t.MeetingID, &t.Text, &t.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return t, nil
}

func (r *TaskRepo) GetSummary(ctx context.Context, meetingID int64) (*domain.Summary, error) {
	s := &domain.Summary{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, meeting_id, text, created_at FROM summaries WHERE meeting_id = $1`,
		meetingID,
	).Scan(&s.ID, &s.MeetingID, &s.Text, &s.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return s, nil
}

func (r *TaskRepo) GetMeetingByID(ctx context.Context, meetingID int64) (*domain.Meeting, error) {
	return r.meetRepo.GetByID(ctx, meetingID)
}

func (r *TaskRepo) UpdateMeetingStatus(ctx context.Context, meetingID int64, status string, errMsg *string) error {
	return r.meetRepo.UpdateStatus(ctx, meetingID, status, errMsg)
}

func (r *TaskRepo) MarkFailed(ctx context.Context, meetingID int64, errMsg string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`UPDATE processing_tasks SET status = 'failed', updated_at = now()
		 WHERE meeting_id = $1`, meetingID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx,
		`UPDATE meetings SET status = 'failed', error_message = $1, updated_at = now()
		 WHERE id = $2`, errMsg, meetingID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *TaskRepo) MarkCompleted(ctx context.Context, meetingID int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`UPDATE processing_tasks SET status = 'completed', updated_at = now()
		 WHERE meeting_id = $1`, meetingID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx,
		`UPDATE meetings SET status = 'completed', updated_at = now()
		 WHERE id = $1`, meetingID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
