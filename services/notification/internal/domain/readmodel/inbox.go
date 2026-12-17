package readmodel

import (
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/notification/internal/domain/inapp"
)

type Cursor struct {
	Time time.Time
	ID   uuid.UUID
}

type InboxPage struct {
	Notifications []*inapp.Notification
	Next          *Cursor
}
