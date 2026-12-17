package assessmenttemplate

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) UpdateRevision(
	ctx context.Context,
	actorID, templateID, revisionID uuid.UUID,
	expected int64,
	configuration revision.Configuration,
	tasks []task.Task,
) (*revision.Revision, error) {
	if actorID == uuid.Nil {
		return nil, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	parent, err := s.templates.GetByID(ctx, templateID)
	if err != nil {
		return nil, apperr.Dependency("load template", err)
	}

	scope := access.Scope{CompanyID: parent.CompanyID, TemplateID: parent.ID}
	if err := s.authorizer.Authorize(ctx, actorID, scope, access.ManageTemplate); err != nil {
		return nil, apperr.Access("authorize template", err)
	}

	var result *revision.Revision
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		entity, err := s.revisions.Lock(tx, templateID, revisionID)
		if err != nil {
			return apperr.Dependency("lock revision", err)
		}

		if err := entity.ExpectVersion(expected); err != nil {
			return apperr.Domain("revision version", err)
		}

		now := s.clock.Now().UTC()
		if err := entity.ReplaceDraft(configuration, tasks, now); err != nil {
			return apperr.Domain("replace draft", err)
		}

		if err := s.revisions.Update(tx, entity, expected); err != nil {
			return apperr.Dependency("save draft", err)
		}

		payload, err := s.encoder.Encode(event.TemplateRevisionUpdated{
			RevisionID: entity.ID,
			TemplateID: templateID,
			Version:    entity.Version,
		})
		if err != nil {
			return apperr.New(apperr.Internal, "assessment_event_encoding_failed", "could not encode TemplateRevisionUpdated", err)
		}

		if err := s.outbox.Create(
			tx, s.ids.New(), s.ids.New(), entity.ID,
			"TemplateRevision", "TemplateRevisionUpdated",
			entity.Version, payload, now,
		); err != nil {
			return apperr.Dependency("save TemplateRevisionUpdated event", err)
		}

		result = entity
		return nil
	})
	if err != nil {
		return nil, apperr.Dependency("update revision transaction", err)
	}

	return result, nil
}
