package assessmentview

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) GetScope(ctx context.Context, id uuid.UUID) (access.Scope, error) {
	const query = `
SELECT t.company_id,t.id,r.id,s.id,s.candidate_id,s.application_id
FROM public.assessment_sessions s
JOIN public.template_revisions r ON r.id=s.revision_id
JOIN public.assessment_templates t ON t.id=r.template_id
WHERE s.id=$1
`
	var scope access.Scope
	err := r.client.Executor(ctx).QueryRow(ctx, query, id).Scan(&scope.CompanyID, &scope.TemplateID, &scope.RevisionID, &scope.SessionID, &scope.CandidateID, &scope.ApplicationID)
	if err != nil {
		return access.Scope{}, repository.Errors.Translate("assessmentview.GetScope", err)
	}
	return scope, nil
}
