package domain

import "time"

type ApiKey struct {
	ID        int64
	UserID    int64
	KeyHash   string
	CreatedAt time.Time
}
