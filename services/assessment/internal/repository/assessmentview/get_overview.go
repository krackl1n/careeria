package assessmentview

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) GetOverview(ctx context.Context, sessionID uuid.UUID) (readmodel.Overview, error) {
	const query = `
SELECT t.id,t.title,r.assessment_type,r.time_limit_minutes,r.passing_threshold
FROM public.assessment_sessions s
JOIN public.template_revisions r ON r.id=s.revision_id
JOIN public.assessment_templates t ON t.id=r.template_id
WHERE s.id=$1
`

	var result readmodel.Overview

	var minutes int
	err := r.client.Executor(ctx).QueryRow(ctx, query, sessionID).Scan(&result.TemplateID, &result.Title, &result.AssessmentType, &minutes, &result.PassingThreshold)
	if err != nil {
		return readmodel.Overview{}, repository.Errors.Translate("assessmentview.GetOverview", err)
	}

	result.TimeLimit = time.Duration(minutes) * time.Minute

	return result, nil
}
