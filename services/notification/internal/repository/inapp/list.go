package inapp

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain/inapp"
	"github.com/krackl1n/careeria/services/notification/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) List(ctx context.Context, recipient uuid.UUID, limit int, cursor *readmodel.Cursor) (readmodel.InboxPage, error) {
	if recipient == uuid.Nil || limit < 1 || limit == math.MaxInt {
		return readmodel.InboxPage{}, repository.ErrInvalid
	}
	var at *time.Time
	var id *uuid.UUID
	if cursor != nil {
		if cursor.Time.IsZero() || cursor.ID == uuid.Nil {
			return readmodel.InboxPage{}, repository.ErrInvalid
		}
		at = &cursor.Time
		id = &cursor.ID
	}
	const query = `
SELECT id, delivery_job_id, recipient_id, title, body, created_at
FROM public.in_app_notifications
WHERE recipient_id = $1
    AND ($2::timestamptz IS NULL OR (created_at, id) < ($2, $3::uuid))
ORDER BY created_at DESC, id DESC
LIMIT $4
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, recipient, at, id, limit+1)
	if err != nil {
		return readmodel.InboxPage{}, repository.Errors.Translate("read inbox", err)
	}
	defer rows.Close()
	page := readmodel.InboxPage{Notifications: make([]*domain.Notification, 0)}
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return readmodel.InboxPage{}, repository.Errors.Translate("scan inbox", err)
		}
		page.Notifications = append(page.Notifications, toDomain(m))
	}
	if err := rows.Err(); err != nil {
		return readmodel.InboxPage{}, repository.Errors.Translate("read inbox", err)
	}
	if len(page.Notifications) > limit {
		page.Notifications = page.Notifications[:limit]
		last := page.Notifications[limit-1]
		page.Next = &readmodel.Cursor{Time: last.CreatedAt, ID: last.ID}
	}
	return page, nil
}
