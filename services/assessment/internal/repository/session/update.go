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

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Session, expected int64) error {
	if err := repository.RequireTransaction(ctx, "session.Update"); err != nil {
		return err
	}

	if entity == nil || expected < 1 || entity.Version <= expected {
		return fmt.Errorf("session.Update: %w", repository.ErrInvalid)
	}

	reviewers := entity.ReviewerIdentityIDs
	if reviewers == nil {
		reviewers = []uuid.UUID{}
	}

	var value, passed, algorithm, evaluationVersion, evaluatedAt any
	if result := entity.Result; result != nil {
		if result.SessionID() != entity.ID || result.RevisionID() != entity.RevisionID || result.SessionVersion() != entity.Version-1 {
			return fmt.Errorf("session.Update result: %w", repository.ErrInvalid)
		}

		value, passed, algorithm, evaluationVersion, evaluatedAt = result.Score(), result.Passed(), result.AlgorithmVersion(), result.SessionVersion(), result.EvaluatedAt()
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
	tag, err := r.client.Executor(ctx).Exec(ctx, query,
		string(entity.Status),
		postgres.OptionalTime(entity.StartedAt),
		postgres.OptionalTime(entity.ExpiresAt),
		postgres.OptionalTime(entity.SubmittedAt),
		value, passed, algorithm, evaluationVersion, evaluatedAt,
		entity.Version, entity.UpdatedAt,
		entity.ID, entity.RevisionID, entity.CandidateID, entity.ApplicationID,
		entity.ValidUntil, entity.CreatedAt, expected, reviewers,
	)
	if err != nil {
		return repository.Errors.Translate("session.Update", err)
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("session.Update: %w", errorsdomain.ErrVersionConflict)
	}

	if entity.Result != nil {
		return r.saveEvidence(ctx, entity)
	}

	return nil
}
