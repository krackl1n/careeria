package notification

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/notification/internal/domain/attempt"
	"github.com/krackl1n/careeria/services/notification/internal/domain/channel"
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

	rev, err := s.revisions.GetByID(ctx, entity.RevisionID)
	if err != nil {
		return apperr.Wrap("read delivery revision", err)
	}
	if err := rev.RequirePublished(); err != nil {
		return apperr.Wrap("check delivery revision", err)
	}

	rendered := entity.Rendered
	outcome := attempt.Outcome{Status: attempt.Succeeded}
	if err := rev.RequireChannel(s.email != nil); err != nil {
		outcome = attempt.Outcome{Status: attempt.Failed, ErrorClass: "CHANNEL_DISABLED"}
	} else if rendered == nil {
		message, err := s.renderer.Render(ctx, rev, entity.Parameters)
		if err != nil {
			outcome = attempt.Outcome{Status: attempt.Failed, ErrorClass: "TEMPLATE"}
		} else {
			rendered = &message
		}
	}
	if err := ctx.Err(); err != nil {
		return apperr.Wrap("render notification", err)
	}

	var delivery *attempt.Attempt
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
		delivery, err = attempt.New(s.ids.New(), id, token, current.AttemptCount, now)
		if err != nil {
			return err
		}
		if err := s.attempts.Create(tx, delivery); err != nil {
			return fmt.Errorf("start delivery attempt: %w", err)
		}
		return s.jobs.Update(tx, current, before)
	})
	if err != nil {
		return apperr.Wrap("start notification attempt", err)
	}

	if outcome.Status == attempt.Succeeded && rev.Channel == channel.Email {
		if err := entity.RequireLease(token, s.clock.Now()); err != nil {
			return apperr.Wrap("check email lease", err)
		}
		recipient, err := s.recipients.GetEmail(ctx, entity.RecipientID)
		switch {
		case err != nil:
			outcome = attempt.RecipientFailure(err)
		case recipient.IdentityID != entity.RecipientID:
			outcome = attempt.Outcome{Status: attempt.Failed, ErrorClass: "RECIPIENT_MISMATCH"}
		default:
			if err := entity.RequireLease(token, s.clock.Now()); err != nil {
				return apperr.Wrap("confirm email lease", err)
			}
			messageID, err := s.email.Send(ctx, id, recipient, *rendered)
			outcome = attempt.ProviderOutcome(messageID, err)
		}
	}

	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.jobs.Lock(tx, id)
		if err != nil {
			return err
		}
		before := current.Version
		now := s.clock.Now()
		switch {
		case outcome.Status == attempt.Succeeded:
			if err := current.Succeed(token, now); err != nil {
				return err
			}
			if rev.Channel == channel.InApp {
				notification, err := inapp.New(s.ids.New(), current.ID, current.RecipientID, *current.Rendered, now)
				if err != nil {
					return err
				}
				if err := s.inbox.Create(tx, notification); err != nil {
					return fmt.Errorf("save inbox notification: %w", err)
				}
			}
		case outcome.Retry:
			next := now.Add(s.backoff.Delay(current.AttemptCount))
			if err := current.RetryDelivery(token, now, next, s.limits.MaxAttempts); err != nil {
				return err
			}
		default:
			if err := current.Fail(token, now); err != nil {
				return err
			}
		}
		if err := delivery.Complete(outcome.Status, outcome.MessageID, outcome.ErrorClass, now); err != nil {
			return err
		}
		if err := s.attempts.Update(tx, delivery); err != nil {
			return err
		}
		return s.jobs.Update(tx, current, before)
	})
	return apperr.Wrap("finish notification attempt", err)
}
