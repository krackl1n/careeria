package assessmenttemplate

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) CreateRevision(
	ctx context.Context,
	actorID, templateID, requestID uuid.UUID,
	expectedTemplate int64,
	configuration revision.Configuration,
) (*revision.Revision, int64, error) {
	if actorID == uuid.Nil {
		return nil, 0, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	parent, err := s.templates.GetByID(ctx, templateID)
	if err != nil {
		return nil, 0, apperr.Dependency("load template", err)
	}

	scope := access.Scope{CompanyID: parent.CompanyID, TemplateID: parent.ID}
	if err := s.authorizer.Authorize(ctx, actorID, scope, access.ManageTemplate); err != nil {
		return nil, 0, apperr.Access("authorize template", err)
	}

	if requestID == uuid.Nil {
		return nil, 0, apperr.Domain("revision request ID", domain.ErrInvalid)
	}

	hash, err := s.hasher.HashRevision(actorID, templateID, configuration)
	if err != nil {
		return nil, 0, apperr.New(apperr.Internal, "assessment_request_hash_failed", "could not hash revision attributes", err)
	}

	var result *revision.Revision
	var version int64
	err = s.creationRetry.Do(ctx, func(attempt context.Context) error {
		return s.transactions.Do(attempt, func(tx context.Context) error {
			parent, err := s.templates.Lock(tx, templateID)
			if err != nil {
				return apperr.Dependency("lock revision template", err)
			}

			id, stored, err := s.requests.GetRevision(tx, requestID)
			if err == nil {
				if stored != hash {
					return apperr.New(apperr.AlreadyExists, "assessment_request_reused", "creation key was used with different attributes", nil)
				}

				result, err = s.revisions.GetByID(tx, id)
				if err != nil {
					return apperr.Dependency("read created revision", err)
				}

				if err := result.RequireTemplate(templateID); err != nil {
					return apperr.Domain("created revision scope", err)
				}

				version = parent.Version
				return nil
			}

			if !errors.Is(err, domain.ErrNotFound) {
				return apperr.Dependency("read revision receipt", err)
			}

			if err := parent.ExpectVersion(expectedTemplate); err != nil {
				return apperr.Domain("template version", err)
			}

			now := s.clock.Now().UTC()
			ordinal, err := parent.ReserveRevision(now)
			if err != nil {
				return apperr.Domain("reserve revision ordinal", err)
			}

			result, err = revision.New(s.ids.New(), templateID, ordinal, configuration, now)
			if err != nil {
				return apperr.Domain("create revision", err)
			}

			if err := s.templates.Update(tx, parent, expectedTemplate); err != nil {
				return apperr.Dependency("save revision ordinal", err)
			}

			if err := s.revisions.Create(tx, result, requestID, hash); err != nil {
				return apperr.Dependency("save revision", err)
			}

			payload, err := s.encoder.Encode(event.TemplateRevisionCreated{
				RevisionID: result.ID,
				TemplateID: templateID,
				Ordinal:    result.Ordinal,
				Version:    result.Version,
			})
			if err != nil {
				return apperr.New(apperr.Internal, "assessment_event_encoding_failed", "could not encode TemplateRevisionCreated", err)
			}

			if err := s.outbox.Create(
				tx, s.ids.New(), s.ids.New(), result.ID,
				"TemplateRevision", "TemplateRevisionCreated",
				result.Version, payload, now,
			); err != nil {
				return apperr.Dependency("save TemplateRevisionCreated event", err)
			}

			version = parent.Version
			return nil
		})
	})
	if err != nil {
		return nil, 0, apperr.Dependency("create revision transaction", err)
	}

	return result, version, nil
}
