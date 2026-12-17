package revision

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) List(ctx context.Context, templateID uuid.UUID, limit int, beforeOrdinal uint32) (readmodel.RevisionPage, error) {
	if limit < 1 || limit > 100 {
		return readmodel.RevisionPage{}, fmt.Errorf("revision.List: %w", repository.ErrInvalid)
	}

	const query = `
SELECT id,template_id,ordinal,assessment_type,status,version,created_at
FROM public.template_revisions
WHERE template_id=$1 AND ($2::bigint=0 OR ordinal<$2)
ORDER BY ordinal DESC
LIMIT $3
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, templateID, beforeOrdinal, limit+1)
	if err != nil {
		return readmodel.RevisionPage{}, repository.Errors.Translate("revision.List", err)
	}

	defer rows.Close()
	result := readmodel.RevisionPage{}
	for rows.Next() {
		var item readmodel.RevisionSummary

		var kind pgtype.Text
		if err := rows.Scan(&item.ID, &item.TemplateID, &item.Ordinal, &kind, &item.Status, &item.Version, &item.CreatedAt); err != nil {
			return readmodel.RevisionPage{}, repository.Errors.Translate("revision.List", err)
		}

		item.AssessmentType = assessmenttype.Type(kind.String)
		result.Revisions = append(result.Revisions, item)
	}
	if err := rows.Err(); err != nil {
		return readmodel.RevisionPage{}, repository.Errors.Translate("revision.List", err)
	}

	if len(result.Revisions) > limit {
		result.NextOrdinal = result.Revisions[limit-1].Ordinal
		result.Revisions = result.Revisions[:limit]
	}

	return result, nil
}
