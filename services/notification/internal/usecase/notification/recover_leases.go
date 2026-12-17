package notification

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/notification/internal/domain/attempt"
	"github.com/krackl1n/careeria/services/notification/internal/usecase/apperr"
)

func (s *Service) RecoverLeases(ctx context.Context, limit int) error {
	err := s.transactions.Do(ctx, func(tx context.Context) error {
		now := s.clock.Now()
		entities, err := s.jobs.LockExpired(tx, now, limit)
		if err != nil {
			return err
		}
		if len(entities) == 0 {
			return nil
		}
		ids := make([]uuid.UUID, len(entities))
		tokens := make([]uuid.UUID, len(entities))
		for i, e := range entities {
			ids[i] = e.ID
			tokens[i] = e.LeaseToken
		}
		attempts, err := s.attempts.GetByLeases(tx, ids, tokens)
		if err != nil {
			return err
		}
		for _, a := range attempts {
			if err := a.Complete(attempt.Unknown, "", "LEASE_EXPIRED", now); err != nil {
				return err
			}
		}
		for _, e := range entities {
			if err := e.Recover(now, now.Add(s.backoff.Delay(e.AttemptCount)), s.limits.MaxAttempts); err != nil {
				return err
			}
		}
		if err := s.attempts.UpdateMany(tx, attempts); err != nil {
			return err
		}
		return s.jobs.UpdateMany(tx, entities)
	})
	return apperr.Wrap("recover notification leases", err)
}
