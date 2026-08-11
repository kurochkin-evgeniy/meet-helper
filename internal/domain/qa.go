package domain

import "time"

type QAHistory struct {
	ID        int64
	UserID    int64
	MeetingID int64
	Question  string
	Answer    string
	CreatedAt time.Time
}
