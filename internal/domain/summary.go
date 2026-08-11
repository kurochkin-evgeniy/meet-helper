package domain

import "time"

type Summary struct {
	ID        int64
	MeetingID int64
	Text      string
	CreatedAt time.Time
}
