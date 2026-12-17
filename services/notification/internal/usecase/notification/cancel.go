package notification

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/usecase/apperr"
)

func (s *Service) Cancel(ctx context.Context, actor, id uuid.UUID, expected int64) (*job.Job, error) {
	if actor == uuid.Nil {
		return nil, apperr.New(apperr.Unauthorized, "notification_identity_required", "trusted identity is required", nil)
	}
	existing, err := s.jobs.GetByID(ctx, id)
	if err != nil {
		return nil, apperr.Wrap("read cancellation target", err)
	}
	if err := s.authorizer.Cancel(ctx, actor, existing.CreatedBy, existing.RecipientID); err != nil {
		return nil, apperr.Wrap("authorize cancellation", err)
	}
	var result *job.Job
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		entity, err := s.jobs.Lock(tx, id)
		if err != nil {
			return err
		}
		if err := entity.ExpectVersion(expected); err != nil {
			return err
		}
		if err := entity.Cancel(s.clock.Now()); err != nil {
			return err
		}
		if err := s.jobs.Update(tx, entity, expected); err != nil {
			return err
		}
		result = entity
		return nil
	})
	if err != nil {
		return nil, apperr.Wrap("cancel notification", err)
	}
	return result, nil
}
