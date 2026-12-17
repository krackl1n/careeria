package revision

import (
	"context"
	"fmt"
	"math"

	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) replaceChildren(ctx context.Context, e *domain.Revision) error {
	const deleteTasks = `DELETE FROM public.assessment_tasks WHERE revision_id=$1`

	const deleteCriteria = `DELETE FROM public.revision_criteria WHERE revision_id=$1`

	const insertTask = `
INSERT INTO public.assessment_tasks(id,revision_id,title,instructions,test_suite_file_id,maximum_score,position,allowed_languages)
VALUES($1,$2,$3,$4,$5,$6,$7,$8)
`

	const insertCriterion = `
INSERT INTO public.revision_criteria(revision_id,key,title,weight,position)
VALUES($1,$2,$3,$4,$5)
`
	batch := &pgx.Batch{}
	batch.Queue(deleteTasks, e.ID)
	batch.Queue(deleteCriteria, e.ID)
	for _, item := range e.Tasks {
		if item.RevisionID() != e.ID || item.MaximumScore() > math.MaxInt64 {
			return fmt.Errorf("revision task encode: %w", repository.ErrInvalid)
		}

		batch.Queue(insertTask, item.ID(), e.ID, item.Title(), item.Instructions(), postgres.OptionalUUID(item.TestSuiteFileID()), int64(item.MaximumScore()), item.Position(), postgres.Strings(item.Languages()))
	}

	for i, c := range e.Configuration.ScoringPolicy.Criteria() {
		batch.Queue(insertCriterion, e.ID, c.Key, c.Title, c.Weight, i)
	}

	results := r.client.Executor(ctx).SendBatch(ctx, batch)
	defer results.Close()
	for range batch.Len() {
		if _, err := results.Exec(); err != nil {
			return repository.Errors.Translate("revision.replaceChildren", err)
		}
	}

	return repository.Errors.Translate("revision.replaceChildren", results.Close())
}
