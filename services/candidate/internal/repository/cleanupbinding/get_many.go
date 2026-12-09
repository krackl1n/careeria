package cleanupbinding

import (
	"context"

	"github.com/google/uuid"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) GetMany(ctx context.Context, ids []uuid.UUID) ([]cleanup.Binding, error) {
	if len(ids) == 0 {
		return []cleanup.Binding{}, nil
	}
	const query = `
SELECT v.id, v.operation_id, r.candidate_id, p.identity_id
FROM public.resume_versions v
JOIN public.resumes r ON r.id = v.resume_id
JOIN public.candidate_profiles p ON p.id = r.candidate_id
WHERE v.id = ANY($1::uuid[])
`

	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("read cleanup bindings", err)
	}
	defer rows.Close()
	result := make([]cleanup.Binding, 0, len(ids))
	for rows.Next() {
		var binding cleanup.Binding
		if err := rows.Scan(&binding.ResumeVersionID, &binding.UploadOperationID, &binding.CandidateID, &binding.IdentityID); err != nil {
			return nil, repository.Errors.Translate("scan cleanup binding", err)
		}
		result = append(result, binding)
	}
	return result, repository.Errors.Translate("read cleanup bindings", rows.Err())
}
