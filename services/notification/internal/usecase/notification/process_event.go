package notification

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/domain/source"
	"github.com/krackl1n/careeria/services/notification/internal/usecase/apperr"
)

func (s *Service) ProcessEvent(
	ctx context.Context,
	consumer string,
	eventID uuid.UUID,
	hash string,
	recipients, revisionIDs []uuid.UUID,
	parameters content.Parameters,
	scheduled time.Time,
) error {
	if consumer == "" || eventID == uuid.Nil || hash == "" {
		return apperr.Wrap("identify notification event", domain.ErrInvalid)
	}
	if err := s.limits.RequireFanout(recipients, revisionIDs); err != nil {
		return apperr.Wrap("bound notification event fanout", err)
	}
	receipt := source.Receipt{Consumer: consumer, EventID: eventID, Hash: hash, Outcome: "SCHEDULED", ProcessedAt: s.clock.Now()}
	err := s.events.Apply(ctx, receipt, func(tx context.Context) error {
		revisions, err := s.revisions.GetMany(tx, revisionIDs)
		if err != nil {
			return err
		}
		if len(revisions) != len(revisionIDs) {
			return domain.ErrNotFound
		}
		templateIDs := make([]uuid.UUID, 0, len(revisions))
		seen := map[uuid.UUID]bool{}
		for _, rev := range revisions {
			if err := rev.RequirePublished(); err != nil {
				return err
			}
			if err := rev.RequireChannel(s.email != nil); err != nil {
				return err
			}
			if !seen[rev.TemplateID] {
				seen[rev.TemplateID] = true
				templateIDs = append(templateIDs, rev.TemplateID)
			}
		}
		templates, err := s.templates.GetMany(tx, templateIDs)
		if err != nil {
			return err
		}
		if len(templates) != len(templateIDs) {
			return domain.ErrNotFound
		}
		for _, t := range templates {
			if err := t.RequireActive(); err != nil {
				return err
			}
		}
		now := s.clock.Now()
		entities := make([]*job.Job, 0, len(recipients)*len(revisionIDs))
		for _, recipient := range recipients {
			for _, rev := range revisions {
				entity, err := job.New(s.ids.New(), uuid.Nil, recipient, rev.ID, parameters, scheduled, now)
				if err != nil {
					return err
				}
				entities = append(entities, entity)
			}
		}
		if err := s.jobs.CreateMany(tx, entities); err != nil {
			return fmt.Errorf("save complete event fanout: %w", err)
		}
		return nil
	})
	return apperr.Wrap("process notification event", err)
}
