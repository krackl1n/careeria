package resume

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) LastOrdinal(ctx context.Context, id uuid.UUID) (int32, error) {
	const lastOrdinalQuery = `
SELECT COALESCE(
                    (SELECT max(ordinal)
                     FROM public.resume_versions
                     WHERE resume_id = t.id),0)
FROM public.resumes t
WHERE t.id = $1
`

	var ordinal int32
	err := r.client.Executor(ctx).QueryRow(ctx, lastOrdinalQuery, id).Scan(&ordinal)
	return ordinal, repository.Errors.Translate("get last resume ordinal", err)
}
