package audit

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) Create(
	ctx context.Context,
	id, companyID, actorID, subjectID uuid.UUID,
	action, reason string,
	occurredAt time.Time,
) error {
	const query = `
INSERT INTO public.company_audit_events (
    id,
    company_id,
    actor_id,
    subject_id,
    action,
    reason,
    occurred_at
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    NULLIF($6,''),
    $7
)
`

	_, err := r.client.Executor(ctx).Exec(ctx, query, id, companyID, actorID, postgres.OptionalUUID(subjectID), action, reason, occurredAt)
	return repository.Errors.Translate("audit.Create", err)
}
