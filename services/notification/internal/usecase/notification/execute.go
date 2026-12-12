package notification

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/notification/internal/domain/attempt"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/inapp"
	"github.com/krackl1n/careeria/services/notification/internal/usecase/apperr"
)

func (s *Service) Execute(ctx context.Context, id, token uuid.UUID) error {
	entity, err := s.jobs.GetByID(ctx, id)
	if err != nil {
		return apperr.Wrap("read delivery job", err)
	}
	if err := entity.RequireLease(token, s.clock.Now()); err != nil {
		return apperr.Wrap("check delivery lease", err)
	}
	var rendered *content.Message
	var renderingError error
	if entity.Rendered == nil {
		rev, err := s.revisions.GetByID(ctx, entity.RevisionID)
		if err != nil {
			return apperr.Wrap("read delivery revision", err)
		}
		if err := rev.RequirePublished(); err != nil {
			return apperr.Wrap("check delivery revision", err)
		}
		if err := rev.RequireInApp(); err != nil {
			return apperr.Wrap("check delivery channel", err)
		}
		value, err := s.renderer.Render(ctx, rev, entity.Parameters)
		renderingError = err
		if err == nil {
			rendered = &value
		}
	}
	if err := ctx.Err(); err != nil {
		return apperr.Wrap("render notification", err)
	}
	var deliveryAttempt *attempt.Attempt
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.jobs.Lock(tx, id)
		if err != nil {
			return err
		}
		before := current.Version
		now := s.clock.Now()
		if err := current.BeginAttempt(token, rendered, now); err != nil {
			return err
		}
		deliveryAttempt, err = attempt.New(s.ids.New(), id, token, current.AttemptCount, now)
		if err != nil {
			return err
		}
		if err := s.attempts.Create(tx, deliveryAttempt); err != nil {
			return fmt.Errorf("start delivery attempt: %w", err)
		}
		return s.jobs.Update(tx, current, before)
	})
	if err != nil {
		return apperr.Wrap("start notification attempt", err)
	}
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.jobs.Lock(tx, id)
		if err != nil {
			return err
		}
		before := current.Version
		now := s.clock.Now()
		if err := current.RequireLease(token, now); err != nil {
			return err
		}
		if renderingError != nil && current.Rendered == nil {
			if err := current.Fail(token, now); err != nil {
				return err
			}
			if err := deliveryAttempt.Complete(attempt.Failed, "", "TEMPLATE", now); err != nil {
				return err
			}
		} else {
			if err := current.Succeed(token, now); err != nil {
				return err
			}
			notification, err := inapp.New(s.ids.New(), current.ID, current.RecipientID, *current.Rendered, now)
			if err != nil {
				return err
			}
			if err := s.inbox.Create(tx, notification); err != nil {
				return fmt.Errorf("save inbox notification: %w", err)
			}
			if err := deliveryAttempt.Complete(attempt.Succeeded, "", "", now); err != nil {
				return err
			}
		}
		if err := s.attempts.Update(tx, deliveryAttempt); err != nil {
			return err
		}
		return s.jobs.Update(tx, current, before)
	})
	return apperr.Wrap("finish notification attempt", err)
}
