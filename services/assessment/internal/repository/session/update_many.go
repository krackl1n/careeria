package session

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) UpdateMany(ctx context.Context, entities []*domain.Session, versions []int64) error {
	if err := repository.RequireTransaction(ctx, "session.UpdateMany"); err != nil {
		return err
	}

	if len(entities) != len(versions) || len(entities) > 1000 {
		return fmt.Errorf("session.UpdateMany: %w", repository.ErrInvalid)
	}

	if len(entities) == 0 {
		return nil
	}

	const query = `
UPDATE public.assessment_sessions s
SET status=$1,
    started_at=$2,
    expires_at=$3,
    submitted_at=$4,
    final_score=$5,
    is_passed=$6,
    algorithm_version=$7,
    evaluation_session_version=$8,
    evaluated_at=$9,
    version=$10,
    updated_at=$11
WHERE id=$12 AND revision_id=$13 AND candidate_id=$14 AND application_id=$15
  AND valid_until=$16 AND created_at=$17 AND version=$18 AND updated_at<=$11
  AND ARRAY(SELECT reviewer_identity_id FROM public.session_reviewers WHERE session_id=s.id ORDER BY position)=$19::uuid[]
  AND status NOT IN ('EVALUATED','EXPIRED')
  AND (
    status='SUBMITTED'
    OR (status='SCHEDULED' AND (
      ($1='EXPIRED' AND clock_timestamp()>=valid_until)
      OR ($1<>'EXPIRED' AND $11<valid_until AND clock_timestamp()<valid_until)))
    OR (status='IN_PROGRESS' AND (
      ($1='EXPIRED' AND clock_timestamp()>=expires_at)
      OR ($1<>'EXPIRED' AND $11<expires_at AND clock_timestamp()<expires_at)))
  )
`
	batch := &pgx.Batch{}
	seen := make(map[uuid.UUID]bool, len(entities))
	for i, entity := range entities {
		expected := versions[i]
		if entity == nil || expected < 1 || entity.Version <= expected {
			return fmt.Errorf("session.UpdateMany: %w", repository.ErrInvalid)
		}

		if seen[entity.ID] {
			return fmt.Errorf("session.UpdateMany duplicate: %w", repository.ErrInvalid)
		}

		seen[entity.ID] = true
		if entity.Result != nil {
			return fmt.Errorf("session.UpdateMany result requires aggregate Update: %w", repository.ErrInvalid)
		}

		reviewers := entity.ReviewerIdentityIDs
		if reviewers == nil {
			reviewers = []uuid.UUID{}
		}

		var value, passed, algorithm, evaluationVersion, evaluatedAt any

		batch.Queue(query,
			string(entity.Status),
			postgres.OptionalTime(entity.StartedAt),
			postgres.OptionalTime(entity.ExpiresAt),
			postgres.OptionalTime(entity.SubmittedAt),
			value, passed, algorithm, evaluationVersion, evaluatedAt,
			entity.Version, entity.UpdatedAt,
			entity.ID, entity.RevisionID, entity.CandidateID, entity.ApplicationID,
			entity.ValidUntil, entity.CreatedAt, expected, reviewers,
		)
	}

	results := r.client.Executor(ctx).SendBatch(ctx, batch)
	defer results.Close()
	for range entities {
		tag, err := results.Exec()
		if err != nil {
			return repository.Errors.Translate("session.UpdateMany", err)
		}

		if tag.RowsAffected() != 1 {
			return fmt.Errorf("session.UpdateMany: %w", errorsdomain.ErrVersionConflict)
		}
	}

	return repository.Errors.Translate("session.UpdateMany", results.Close())
}
