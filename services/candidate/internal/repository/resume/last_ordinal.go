package resume

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

// The use case CASes the Resume in the same transaction as the version insertion.
func (r *PostgresRepository) LastOrdinal(ctx context.Context, id uuid.UUID) (int32, error) {
	var ordinal int32
	err := r.client.Executor(ctx).QueryRow(ctx, `SELECT COALESCE((SELECT max(ordinal) FROM public.resume_versions WHERE resume_id=t.id),0) FROM public.resumes t WHERE t.id=$1`, id).Scan(&ordinal)
	return ordinal, pgutil.Error("get last resume ordinal", err)
}
