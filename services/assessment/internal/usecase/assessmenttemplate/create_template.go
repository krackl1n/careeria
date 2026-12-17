package assessmenttemplate

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/template"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) CreateTemplate(
	ctx context.Context,
	actorID, companyID, requestID uuid.UUID,
	title string,
	configuration revision.Configuration,
) (*template.Template, *revision.Revision, error) {
	if actorID == uuid.Nil {
		return nil, nil, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	if requestID == uuid.Nil {
		return nil, nil, apperr.Domain("template request ID", domain.ErrInvalid)
	}

	if err := s.authorizer.Authorize(ctx, actorID, access.Scope{CompanyID: companyID}, access.CreateTemplate); err != nil {
		return nil, nil, apperr.Access("authorize creation", err)
	}

	hash, err := s.hasher.HashTemplate(actorID, companyID, title, configuration)
	if err != nil {
		return nil, nil, apperr.New(apperr.Internal, "assessment_request_hash_failed", "could not hash creation attributes", err)
	}

	var result *template.Template
	var first *revision.Revision
	err = s.creationRetry.Do(ctx, func(attempt context.Context) error {
		return s.transactions.Do(attempt, func(tx context.Context) error {
			id, stored, err := s.requests.GetTemplate(tx, requestID)
			if err == nil {
				if stored != hash {
					return apperr.New(apperr.AlreadyExists, "assessment_request_reused", "creation key was used with different attributes", nil)
				}

				result, err = s.templates.GetByID(tx, id)
				if err != nil {
					return apperr.Dependency("read created template", err)
				}

				if err := result.RequireCompany(companyID); err != nil {
					return apperr.Domain("created template scope", err)
				}

				first, err = s.revisions.GetByOrdinal(tx, id, 1)
				return apperr.Dependency("read first revision", err)
			}

			if !errors.Is(err, domain.ErrNotFound) {
				return apperr.Dependency("read template receipt", err)
			}

			now := s.clock.Now().UTC()
			result, err = template.New(s.ids.New(), companyID, title, now)
			if err != nil {
				return apperr.Domain("create template", err)
			}

			first, err = revision.New(s.ids.New(), result.ID, 1, configuration, now)
			if err != nil {
				return apperr.Domain("create initial revision", err)
			}

			if err := s.templates.Create(tx, result, requestID, hash); err != nil {
				return apperr.Dependency("save template", err)
			}

			if err := s.revisions.Create(tx, first, requestID, hash); err != nil {
				return apperr.Dependency("save initial revision", err)
			}

			templatePayload, err := s.encoder.Encode(event.AssessmentTemplateCreated{
				TemplateID: result.ID,
				CompanyID:  companyID,
				Version:    result.Version,
				CreatedAt:  now,
			})
			if err != nil {
				return apperr.New(apperr.Internal, "assessment_event_encoding_failed", "could not encode AssessmentTemplateCreated", err)
			}

			if err := s.outbox.Create(
				tx, s.ids.New(), s.ids.New(), result.ID,
				"AssessmentTemplate", "AssessmentTemplateCreated",
				result.Version, templatePayload, now,
			); err != nil {
				return apperr.Dependency("save AssessmentTemplateCreated event", err)
			}

			revisionPayload, err := s.encoder.Encode(event.TemplateRevisionCreated{
				RevisionID: first.ID,
				TemplateID: result.ID,
				Ordinal:    1,
				Version:    first.Version,
			})
			if err != nil {
				return apperr.New(apperr.Internal, "assessment_event_encoding_failed", "could not encode TemplateRevisionCreated", err)
			}

			if err := s.outbox.Create(
				tx, s.ids.New(), s.ids.New(), first.ID,
				"TemplateRevision", "TemplateRevisionCreated",
				first.Version, revisionPayload, now,
			); err != nil {
				return apperr.Dependency("save TemplateRevisionCreated event", err)
			}

			return nil
		})
	})
	if err != nil {
		return nil, nil, apperr.Dependency("create template transaction", err)
	}

	return result, first, nil
}
