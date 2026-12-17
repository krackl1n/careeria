package assessmenttemplate

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/template"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) UpdateTemplate(
	ctx context.Context,
	actorID, templateID uuid.UUID,
	expected int64,
	title string,
) (*template.Template, error) {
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

	var result *template.Template
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		entity, err := s.templates.Lock(tx, templateID)
		if err != nil {
			return apperr.Dependency("lock template", err)
		}

		if err := entity.ExpectVersion(expected); err != nil {
			return apperr.Domain("template version", err)
		}

		now := s.clock.Now().UTC()
		if err := entity.Rename(title, now); err != nil {
			return apperr.Domain("rename template", err)
		}

		result = entity
		if entity.Version == expected {
			return nil
		}

		if err := s.templates.Update(tx, entity, expected); err != nil {
			return apperr.Dependency("save template", err)
		}

		payload, err := s.encoder.Encode(event.AssessmentTemplateUpdated{
			TemplateID: entity.ID,
			CompanyID:  entity.CompanyID,
			Version:    entity.Version,
		})
		if err != nil {
			return apperr.New(apperr.Internal, "assessment_event_encoding_failed", "could not encode AssessmentTemplateUpdated", err)
		}

		if err := s.outbox.Create(
			tx, s.ids.New(), s.ids.New(), entity.ID,
			"AssessmentTemplate", "AssessmentTemplateUpdated",
			entity.Version, payload, now,
		); err != nil {
			return apperr.Dependency("save AssessmentTemplateUpdated event", err)
		}

		return nil
	})
	if err != nil {
		return nil, apperr.Dependency("update template transaction", err)
	}

	return result, nil
}
