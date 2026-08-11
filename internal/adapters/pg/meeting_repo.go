package pg

import (
	"context"
	"log/slog"
	"meet-helper/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MeetingRepo struct {
	pool *pgxpool.Pool
}

func NewMeetingRepo(pool *pgxpool.Pool) *MeetingRepo {
	return &MeetingRepo{pool: pool}
}

func (r *MeetingRepo) Create(ctx context.Context, m *domain.Meeting) (int64, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO meetings (user_id, file_name, file_path, status)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		m.UserID, m.FileName, m.FilePath, m.Status,
	).Scan(&m.ID)
	if err != nil {
		slog.Error("Create meeting failed", "error", err)
		return 0, err
	}
	return m.ID, nil
}

func (r *MeetingRepo) CreateTx(ctx context.Context, tx pgx.Tx, m *domain.Meeting) (int64, error) {
	err := tx.QueryRow(ctx,
		`INSERT INTO meetings (user_id, file_name, file_path, status)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		m.UserID, m.FileName, m.FilePath, m.Status,
	).Scan(&m.ID)
	return m.ID, err
}

func (r *MeetingRepo) GetByID(ctx context.Context, meetingID int64) (*domain.Meeting, error) {
	m := &domain.Meeting{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, file_name, file_path, status,
		        COALESCE(error_message, ''), created_at, updated_at
		 FROM meetings WHERE id = $1`, meetingID,
	).Scan(&m.ID, &m.UserID, &m.FileName, &m.FilePath, &m.Status,
		&m.ErrorMessage, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return m, nil
}

func (r *MeetingRepo) ListByUser(ctx context.Context, userID int64) ([]domain.Meeting, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT m.id, m.user_id, m.file_name, m.file_path, m.status,
		        COALESCE(m.error_message, ''), m.created_at, m.updated_at,
		        COALESCE(s.text, '')
		 FROM meetings m
		 LEFT JOIN summaries s ON s.meeting_id = m.id
		 WHERE m.user_id = $1
		 ORDER BY m.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var meetings []domain.Meeting
	for rows.Next() {
		var m domain.Meeting
		var summaryText string
		if err := rows.Scan(&m.ID, &m.UserID, &m.FileName, &m.FilePath, &m.Status,
			&m.ErrorMessage, &m.CreatedAt, &m.UpdatedAt, &summaryText); err != nil {
			return nil, err
		}
		meetings = append(meetings, m)
	}
	return meetings, rows.Err()
}

func (r *MeetingRepo) FindByKeyword(ctx context.Context, userID int64, keyword string) ([]domain.Meeting, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT m.id, m.file_name, m.status, m.created_at,
		        COALESCE(s.text, t.text, '')
		 FROM meetings m
		 LEFT JOIN transcriptions t ON t.meeting_id = m.id
		 LEFT JOIN summaries s ON s.meeting_id = m.id
		 WHERE m.user_id = $1
		   AND (
		       t.fts @@ plainto_tsquery('russian', $2)
		       OR s.fts @@ plainto_tsquery('russian', $2)
		   )
		 ORDER BY
		   ts_rank(t.fts, plainto_tsquery('russian', $2)) +
		   ts_rank(s.fts, plainto_tsquery('russian', $2)) DESC
		 LIMIT 50`, userID, keyword)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var meetings []domain.Meeting
	for rows.Next() {
		var m domain.Meeting
		var snippet string
		if err := rows.Scan(&m.ID, &m.FileName, &m.Status, &m.CreatedAt, &snippet); err != nil {
			return nil, err
		}
		meetings = append(meetings, m)
	}
	return meetings, rows.Err()
}

func (r *MeetingRepo) UpdateStatus(ctx context.Context, meetingID int64, status string, errMsg *string) error {
	var err error
	if errMsg != nil {
		_, err = r.pool.Exec(ctx,
			`UPDATE meetings SET status = $1, error_message = $2, updated_at = now() WHERE id = $3`,
			status, *errMsg, meetingID)
	} else {
		_, err = r.pool.Exec(ctx,
			`UPDATE meetings SET status = $1, updated_at = now() WHERE id = $2`,
			status, meetingID)
	}
	return err
}

func (r *MeetingRepo) Delete(ctx context.Context, userID, meetingID int64) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM meetings WHERE id = $1 AND user_id = $2`,
		meetingID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
