package session

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Session, requestID uuid.UUID, requestHash string) error {
	if err := repository.RequireTransaction(ctx, "session.Create"); err != nil {
		return err
	}

	if entity == nil || entity.Version != 1 {
		return fmt.Errorf("session.Create: %w", repository.ErrInvalid)
	}

	if err := repository.ValidateCreation(requestID, requestHash); err != nil {
		return err
	}

	if entity.Status != domain.Scheduled || entity.Result != nil {
		return fmt.Errorf("session.Create: %w", repository.ErrInvalid)
	}

	const guardQuery = `
SELECT id FROM public.template_revisions WHERE id=$1 AND status='PUBLISHED'
`

	var revisionID uuid.UUID
	if err := r.client.Executor(ctx).QueryRow(ctx, guardQuery, entity.RevisionID).Scan(&revisionID); err != nil {
		if postgres.ClassifyError(err) == postgres.ErrorNotFound {
			return fmt.Errorf("session.Create revision guard: %w", errorsdomain.ErrNotPublished)
		}

		return repository.Errors.Translate("session.Create revision guard", err)
	}

	const query = `
INSERT INTO public.assessment_sessions (
    id,
    revision_id,
    candidate_id,
    application_id,
    status,
    valid_until,
    version,
    created_at,
    updated_at,
    create_request_id,
    create_request_hash
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11
)
`
	_, err := r.client.Executor(ctx).Exec(ctx, query,
		entity.ID,
		entity.RevisionID,
		entity.CandidateID,
		entity.ApplicationID,
		string(entity.Status),
		entity.ValidUntil,
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
		requestID,
		requestHash,
	)
	if err != nil {
		return repository.Errors.Translate("session.Create", err)
	}

	const reviewersQuery = `
INSERT INTO public.session_reviewers(session_id,reviewer_identity_id,position)
SELECT $1,identity_id,(ordinality-1)::integer
FROM unnest($2::uuid[]) WITH ORDINALITY AS reviewers(identity_id,ordinality)
`
	_, err = r.client.Executor(ctx).Exec(ctx, reviewersQuery, entity.ID, entity.ReviewerIdentityIDs)
	if err != nil {
		return repository.Errors.Translate("session.Create reviewers", err)
	}

	return nil
}
