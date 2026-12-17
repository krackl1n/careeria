package notification

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/usecase/apperr"
)

func (s *Service) Schedule(ctx context.Context, actor, requestID, recipient, revisionID uuid.UUID, parameters content.Parameters, scheduled time.Time) (*job.Job, error) {
	if actor == uuid.Nil {
		return nil, apperr.New(apperr.Unauthorized, "notification_identity_required", "trusted identity is required", nil)
	}
	if requestID == uuid.Nil {
		return nil, apperr.Wrap("schedule request ID", domain.ErrInvalid)
	}
	if err := s.authorizer.Schedule(ctx, actor, recipient); err != nil {
		return nil, apperr.Wrap("authorize scheduling", err)
	}
	hash, err := s.hasher.Hash(actor, recipient, revisionID, parameters, scheduled.UTC())
	if err != nil {
		return nil, apperr.New(apperr.Internal, "notification_hash_failed", "could not hash notification attributes", err)
	}
	var result *job.Job
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		id, stored, receiptErr := s.jobs.CreationReceipt(tx, requestID)
		if receiptErr == nil {
			if stored != hash {
				return domain.ErrAlreadyExists
			}
			result, receiptErr = s.jobs.GetByID(tx, id)
			return receiptErr
		}
		if !errors.Is(receiptErr, domain.ErrNotFound) {
			return fmt.Errorf("read scheduling receipt: %w", receiptErr)
		}
		rev, err := s.revisions.GetByID(tx, revisionID)
		if err != nil {
			return fmt.Errorf("read notification revision: %w", err)
		}
		if err := rev.RequirePublished(); err != nil {
			return err
		}
		if err := rev.RequireChannel(s.email != nil); err != nil {
			return err
		}
		parent, err := s.templates.GetByID(tx, rev.TemplateID)
		if err != nil {
			return fmt.Errorf("read notification template: %w", err)
		}
		if err := parent.RequireActive(); err != nil {
			return err
		}
		entity, err := job.New(s.ids.New(), actor, recipient, revisionID, parameters, scheduled, s.clock.Now())
		if err != nil {
			return err
		}
		if err := s.jobs.Create(tx, entity, requestID, hash); err != nil {
			return fmt.Errorf("save scheduled notification: %w", err)
		}
		result = entity
		return nil
	})
	if errors.Is(err, domain.ErrAlreadyExists) {
		original := err
		err = s.transactions.Do(ctx, func(tx context.Context) error {
			id, stored, receiptErr := s.jobs.CreationReceipt(tx, requestID)
			if errors.Is(receiptErr, domain.ErrNotFound) {
				return original
			}
			if receiptErr != nil {
				return receiptErr
			}
			if stored != hash {
				return domain.ErrAlreadyExists
			}
			result, receiptErr = s.jobs.GetByID(tx, id)
			return receiptErr
		})
	}
	if err != nil {
		return nil, apperr.Wrap("schedule notification", err)
	}
	return result, nil
}
