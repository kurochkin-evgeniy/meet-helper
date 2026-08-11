package pg

import (
	"context"
	"errors"
	"meet-helper/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ApiKeyRepo struct {
	pool *pgxpool.Pool
}

func NewApiKeyRepo(pool *pgxpool.Pool) *ApiKeyRepo {
	return &ApiKeyRepo{pool: pool}
}

func (r *ApiKeyRepo) Create(ctx context.Context, userID int64, keyHash string) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO api_keys (user_id, key_hash) VALUES ($1, $2)`,
		userID, keyHash)
	return err
}

func (r *ApiKeyRepo) GetUserIDByKey(ctx context.Context, keyHash string) (int64, error) {
	var userID int64
	err := r.pool.QueryRow(ctx,
		`SELECT user_id FROM api_keys WHERE key_hash = $1`, keyHash,
	).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, domain.ErrNotFound
		}
		return 0, err
	}
	return userID, nil
}
