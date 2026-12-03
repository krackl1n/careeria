package experience

import (
	"context"

	"github.com/google/uuid"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Experience, requestID uuid.UUID, requestHash string) error {
	if entity == nil || requestID == uuid.Nil || requestHash == "" {
		return errorsdomain.ErrInvalid
	}
	s := entity.Snapshot()
	if s.Version != 1 {
		return errorsdomain.ErrInvalid
	}
	args, err := values(s)
	if err != nil {
		return err
	}
	args = append(args, requestID, requestHash)
	_, err = r.client.Executor(ctx).Exec(ctx, `INSERT INTO public.work_experiences(id,candidate_id,company_name,company_id,title,description,started_on,ended_on,version,created_at,updated_at,create_request_id,create_request_hash) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`, args...)
	return pgutil.Error("create experience", err)
}
