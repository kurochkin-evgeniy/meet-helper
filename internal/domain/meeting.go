package domain

import "time"

type Meeting struct {
	ID           int64
	UserID       int64
	FileName     string
	FilePath     string
	Status       string
	ErrorMessage string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
