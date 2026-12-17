package revision

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) readChildren(ctx context.Context, id uuid.UUID) ([]grading.Criterion, []task.Task, error) {
	const criteriaQuery = `
SELECT key,title,weight
FROM public.revision_criteria
WHERE revision_id=$1
ORDER BY position
`
	rows, err := r.client.Executor(ctx).Query(ctx, criteriaQuery, id)
	if err != nil {
		return nil, nil, repository.Errors.Translate("revision.readCriteria", err)
	}

	defer rows.Close()
	criteria := make([]grading.Criterion, 0)
	for rows.Next() {
		var c grading.Criterion
		if err := rows.Scan(&c.Key, &c.Title, &c.Weight); err != nil {
			return nil, nil, repository.Errors.Translate("revision.readCriteria", err)
		}

		criteria = append(criteria, c)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, repository.Errors.Translate("revision.readCriteria", err)
	}

	rows.Close()

	const tasksQuery = `
SELECT id,title,instructions,test_suite_file_id,maximum_score,position,allowed_languages
FROM public.assessment_tasks
WHERE revision_id=$1
ORDER BY position,id
`
	rows, err = r.client.Executor(ctx).Query(ctx, tasksQuery, id)
	if err != nil {
		return nil, nil, repository.Errors.Translate("revision.readTasks", err)
	}

	defer rows.Close()
	tasks := make([]task.Task, 0)
	for rows.Next() {
		var taskID uuid.UUID

		var title, instructions string

		var file pgtype.UUID

		var maximum uint64

		var position uint32

		var languages []string
		if err := rows.Scan(&taskID, &title, &instructions, &file, &maximum, &position, &languages); err != nil {
			return nil, nil, repository.Errors.Translate("revision.readTasks", err)
		}

		item, err := task.New(taskID, id, title, instructions, postgres.UUIDValue(file), maximum, position, languages)
		if err != nil {
			return nil, nil, fmt.Errorf("revision task decode: %w", repository.ErrInvalid)
		}

		tasks = append(tasks, item)
	}

	return criteria, tasks, repository.Errors.Translate("revision.readTasks", rows.Err())
}
