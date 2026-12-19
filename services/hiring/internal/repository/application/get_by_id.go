package application

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.JobApplication, error) {
	const query = selectApplication + `
WHERE id = $1
`
	source := r.client.Executor(ctx).QueryRow(ctx, query, id)
	model, err := scan(source)
	if err != nil {
		return nil, databaseErrors.Translate("application.GetByID", err)
	}
	return toDomain(model), nil
}

func (r *PostgresRepository) ListScoped(ctx context.Context, candidate, vacancy, after uuid.UUID, limit int) ([]*domain.JobApplication, error) {
	const query = selectApplication + ` WHERE id>$1 AND ((candidate_id=$2 AND NOT candidate_hidden) OR vacancy_id=$3) ORDER BY id LIMIT $4`
	rows, err := r.client.Executor(ctx).Query(ctx, query, after, candidate, vacancy, limit)
	if err != nil {
		return nil, databaseErrors.Translate("application.ListScoped", err)
	}
	defer rows.Close()
	var items []*domain.JobApplication
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, databaseErrors.Translate("application.ListScoped", err)
		}
		items = append(items, toDomain(v))
	}
	return items, rows.Err()
}

func (r *PostgresRepository) ListReviews(ctx context.Context, company, after uuid.UUID, limit int) ([]*domain.JobApplication, error) {
	rows, err := r.client.Executor(ctx).Query(ctx, selectApplication+` WHERE review_company_id=$1 AND id>$2 AND current_stage IN ('SCREENING','TECH_ASSESSMENT') ORDER BY id LIMIT $3`, company, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []*domain.JobApplication
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, toDomain(m))
	}
	return items, rows.Err()
}

// Review decisions have their own state. The application version numbers stage transitions.
func (r *PostgresRepository) SaveReview(ctx context.Context, id, actor uuid.UUID, version int64, decision, company, title string) (bool, error) {
	const request = `UPDATE public.applications SET review_status='REQUESTED', review_company_id=$4,
 review_vacancy_title=$5, review_requested_by=$2, review_requested_at=now(), updated_at=now()
 WHERE id=$1 AND version=$3 AND current_stage IN ('SCREENING','TECH_ASSESSMENT') AND review_status=''`
	const decide = `UPDATE public.applications SET review_status=$5, reviewed_by=$2, reviewed_at=now(), updated_at=now()
 WHERE id=$1 AND version=$3 AND current_stage IN ('SCREENING','TECH_ASSESSMENT') AND review_status='REQUESTED'
 AND review_company_id=$4 AND review_requested_by<>$2`
	query, value := decide, decision
	if decision == "REQUESTED" {
		query, value = request, title
	}
	result, err := r.client.Executor(ctx).Exec(ctx, query, id, actor, version, company, value)
	if err != nil {
		return false, err
	}
	return result.RowsAffected() == 1, nil
}

func (r *PostgresRepository) EditSubmission(ctx context.Context, id uuid.UUID, revision int64, submission domain.Submission, hide bool) (bool, error) {
	const update = `UPDATE public.applications SET cover_letter=$3,resume_id=NULLIF($4,'')::uuid,
 resume_version_id=NULLIF($5,'')::uuid,resume_title=$6,updated_at=now(),submission_revision=submission_revision+1
 WHERE id=$1 AND submission_revision=$2 AND current_stage='APPLIED' AND NOT candidate_hidden`
	const remove = `UPDATE public.applications SET candidate_hidden=true,submission_revision=submission_revision+1
 WHERE id=$1 AND submission_revision=$2 AND current_stage IN ('WITHDRAWN','REJECTED','HIRED') AND NOT candidate_hidden`
	query := update
	args := []any{id, revision, submission.CoverLetter, submission.ResumeID, submission.ResumeVersionID, submission.ResumeTitle}
	if hide {
		query = remove
		args = args[:2]
	}
	tag, err := r.client.Executor(ctx).Exec(ctx, query, args...)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
