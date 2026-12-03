package experience

import (
	"context"

	"github.com/google/uuid"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

const deleteQuery = `
DELETE
FROM public.work_experiences
WHERE id = $1
    AND candidate_id = $2
    AND VERSION = $3
`

func (r *PostgresRepository) Delete(ctx context.Context, id, candidateID uuid.UUID, expected int64) error {
	if expected < 1 {
		return errorsdomain.ErrInvalid
	}

	tag, err := r.client.Executor(ctx).Exec(ctx, deleteQuery, id, candidateID, expected)
	if err != nil {
		return pgutil.Error("delete experience", err)
	}

	if tag.RowsAffected() != 1 {
		return errorsdomain.ErrConflict
	}

	return nil
}
