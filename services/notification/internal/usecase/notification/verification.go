package notification

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/recipient"
	"github.com/krackl1n/careeria/services/notification/internal/domain/source"
	"github.com/krackl1n/careeria/services/notification/internal/usecase/apperr"
)

func (s *Service) SendVerification(ctx context.Context, consumer string, id uuid.UUID, hash string, address recipient.Email, code string, expires time.Time) error {
	now := s.clock.Now()
	if s.email == nil || !now.Before(expires) {
		return s.IgnoreEvent(ctx, consumer, id, hash)
	}
	receipt := source.Receipt{Consumer: consumer, EventID: id, Hash: hash, Outcome: "SCHEDULED", ProcessedAt: now}
	err := s.events.Apply(ctx, receipt, func(tx context.Context) error {
		_, err := s.email.Send(tx, id, address, content.Message{Subject: "Подтверждение почты Careeria", Body: fmt.Sprintf("Код подтверждения Careeria — %s.\n\nВведите его на странице регистрации. Если вы не запрашивали код, проигнорируйте это письмо.", code)})
		return err
	})
	return apperr.Wrap("deliver verification email", err)
}
