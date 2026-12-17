package notification

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/notification/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/notification/internal/usecase/apperr"
)

func (s *Service) GetInbox(ctx context.Context, actor uuid.UUID, limit int, cursor *readmodel.Cursor) (readmodel.InboxPage, error) {
	if actor == uuid.Nil {
		return readmodel.InboxPage{}, apperr.New(apperr.Unauthorized, "notification_identity_required", "trusted identity is required", nil)
	}
	result, err := s.inbox.List(ctx, actor, limit, cursor)
	if err != nil {
		return readmodel.InboxPage{}, apperr.Wrap("get notification inbox", err)
	}
	return result, nil
}
