package notification

import (
	"context"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/usecase/apperr"
)

func (s *Service) QuarantineEvent(ctx context.Context, consumer, topic string, partition int32, offset int64, hash, reason string) error {
	if consumer == "" || topic == "" || hash == "" || reason == "" || partition < 0 || offset < 0 {
		return apperr.Wrap("identify quarantined event", domain.ErrInvalid)
	}
	err := s.transactions.Do(ctx, func(tx context.Context) error {
		return s.quarantine.Create(tx, consumer, topic, partition, offset, hash, reason, s.clock.Now())
	})
	return apperr.Wrap("quarantine notification event", err)
}
