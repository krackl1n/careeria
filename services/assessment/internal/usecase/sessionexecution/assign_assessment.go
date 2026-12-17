package sessionexecution

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) AssignAssessment(
	ctx context.Context,
	actorID, revisionID, candidateID, applicationID, requestID uuid.UUID,
	reviewers []uuid.UUID,
	validUntil time.Time,
) (*session.Session, error) {
	if actorID == uuid.Nil {
		return nil, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	if requestID == uuid.Nil {
		return nil, apperr.Domain("assignment request ID", domain.ErrInvalid)
	}

	source, err := s.revisions.GetByID(ctx, revisionID)
	if err != nil {
		return nil, apperr.Dependency("read assignment revision", err)
	}

	parent, err := s.templates.GetByID(ctx, source.TemplateID)
	if err != nil {
		return nil, apperr.Dependency("read assignment template", err)
	}

	scope := access.Scope{
		CompanyID:     parent.CompanyID,
		TemplateID:    parent.ID,
		RevisionID:    revisionID,
		CandidateID:   candidateID,
		ApplicationID: applicationID,
	}

	if err := s.authorizer.Authorize(ctx, actorID, scope, access.AssignAssessment); err != nil {
		return nil, apperr.Access("authorize assignment", err)
	}

	hash, err := s.hasher.HashAssignment(actorID, revisionID, candidateID, applicationID, reviewers, validUntil)
	if err != nil {
		return nil, apperr.New(apperr.Internal, "assessment_request_hash_failed", "could not hash assignment attributes", err)
	}

	id, stored, receiptErr := s.requests.GetSession(ctx, requestID)
	if receiptErr == nil {
		if stored != hash {
			return nil, apperr.New(apperr.AlreadyExists, "assessment_request_reused", "creation key was used with different attributes", nil)
		}

		existing, err := s.sessions.GetByID(ctx, id)
		return existing, apperr.Dependency("read assigned assessment", err)
	}

	if !errors.Is(receiptErr, domain.ErrNotFound) {
		return nil, apperr.Dependency("read assignment receipt", receiptErr)
	}

	if err := s.applications.RequireCandidate(ctx, parent.CompanyID, applicationID, candidateID); err != nil {
		return nil, apperr.Dependency("verify application candidate", err)
	}

	if len(reviewers) > 0 {
		if err := s.identities.RequireActive(ctx, reviewers); err != nil {
			return nil, apperr.Dependency("verify reviewer identities", err)
		}
	}

	var result *session.Session
	err = s.creationRetry.Do(ctx, func(attempt context.Context) error {
		return s.transactions.Do(attempt, func(tx context.Context) error {
			id, stored, err := s.requests.GetSession(tx, requestID)
			if err == nil {
				if stored != hash {
					return apperr.New(apperr.AlreadyExists, "assessment_request_reused", "creation key was used with different attributes", nil)
				}

				result, err = s.sessions.GetByID(tx, id)
				return apperr.Dependency("read assigned assessment", err)
			}

			if !errors.Is(err, domain.ErrNotFound) {
				return apperr.Dependency("read assignment receipt", err)
			}

			now := s.clock.Now().UTC()
			result, err = session.Assign(s.ids.New(), source, candidateID, applicationID, reviewers, validUntil, now)
			if err != nil {
				return apperr.Domain("assign assessment", err)
			}

			if err := s.sessions.Create(tx, result, requestID, hash); err != nil {
				return apperr.Dependency("save assignment", err)
			}

			payload, err := s.encoder.Encode(event.AssessmentAssigned{
				SessionID:     result.ID,
				RevisionID:    revisionID,
				CandidateID:   candidateID,
				ApplicationID: applicationID,
				Version:       result.Version,
				ValidUntil:    validUntil.UTC(),
			})
			if err != nil {
				return apperr.New(apperr.Internal, "assessment_event_encoding_failed", "could not encode AssessmentAssigned", err)
			}

			if err := s.outbox.Create(
				tx, s.ids.New(), s.ids.New(), result.ID,
				"AssessmentSession", "AssessmentAssigned",
				result.Version, payload, now,
			); err != nil {
				return apperr.Dependency("save AssessmentAssigned event", err)
			}

			return nil
		})
	})
	if err != nil {
		return nil, apperr.Dependency("assign assessment transaction", err)
	}

	return result, nil
}
