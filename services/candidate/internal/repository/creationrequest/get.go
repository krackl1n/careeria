package creationrequest

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

var queries = map[string]string{
	"resume":     `SELECT id,create_request_hash FROM public.resumes WHERE create_request_id=$1`,
	"profile":    `SELECT id, create_request_hash FROM public.candidate_profiles WHERE create_request_id=$1`,
	"education":  `SELECT id, create_request_hash FROM public.educations WHERE create_request_id=$1`,
	"experience": `SELECT id, create_request_hash FROM public.work_experiences WHERE create_request_id=$1`,
}

func (r *PostgresRepository) Get(ctx context.Context, resource string, requestID uuid.UUID) (uuid.UUID, string, error) {
	query, ok := queries[resource]
	if !ok {
		return uuid.Nil, "", fmt.Errorf("find creation receipt: %w: unknown resource", domain.ErrInvalid)
	}
	var id uuid.UUID
	var hash string
	err := r.client.Executor(ctx).QueryRow(ctx, query, requestID).Scan(&id, &hash)
	if err != nil {
		return uuid.Nil, "", repository.Errors.Translate("find "+resource+" creation receipt", err)
	}
	return id, hash, nil
}
