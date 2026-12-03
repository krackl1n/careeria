package resumeversion

import (
	"context"

	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

const createQuery = `
INSERT INTO public.resume_versions(id, resume_id, ordinal, operation_id, request_hash, file_id, status, original_filename, verified_mime_type, verified_size_bytes, verified_checksum, ready_at, VERSION, created_at, updated_at)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
`

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Version) error {
	if entity == nil {
		return errorsdomain.ErrInvalid
	}

	s := (*entity)
	if s.Version != 1 {
		return errorsdomain.ErrInvalid
	}

	args, err := values(s)
	if err != nil {
		return err
	}

	_, err = r.client.Executor(ctx).Exec(ctx, createQuery, args...)
	return pgutil.Error("create resumeversion", err)
}
