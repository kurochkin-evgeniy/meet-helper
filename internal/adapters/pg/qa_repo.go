package pg

import (
	"context"
	"meet-helper/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type QARepo struct {
	pool *pgxpool.Pool
}

func NewQARepo(pool *pgxpool.Pool) *QARepo {
	return &QARepo{pool: pool}
}

func (r *QARepo) Create(ctx context.Context, qa *domain.QAHistory) (int64, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO qa_history (user_id, meeting_id, question, answer)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		qa.UserID, qa.MeetingID, qa.Question, qa.Answer,
	).Scan(&qa.ID)
	return qa.ID, err
}

func (r *QARepo) DeleteByMeetingID(ctx context.Context, meetingID int64) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM qa_history WHERE meeting_id = $1`, meetingID)
	return err
}
