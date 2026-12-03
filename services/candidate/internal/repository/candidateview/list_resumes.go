package candidateview

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func (r *PostgresReader) ListResumes(ctx context.Context, candidateID uuid.UUID, owner bool, limit int, cursor *view.Cursor) (view.ResumePage, error) {
	if err := pgutil.Page(limit, cursor); err != nil {
		return view.ResumePage{}, err
	}
	var at, id any
	if cursor != nil {
		at = cursor.CreatedAt
		id = cursor.ID
	}
	rows, err := r.client.Executor(ctx).Query(ctx, `SELECT jsonb_build_object('ID',t.id,'CandidateID',t.candidate_id,'Title',t.title,'Language',t.language,'Lifecycle',t.lifecycle,'ActiveVersionID',t.active_version_id,'Version',t.version,'CreatedAt',t.created_at,'UpdatedAt',t.updated_at) FROM public.resumes t JOIN public.candidate_profiles p ON p.id=t.candidate_id WHERE t.candidate_id=$1 AND ($2 OR (p.lifecycle='ACTIVE' AND p.visibility='RECRUITERS' AND t.lifecycle='ACTIVE' AND EXISTS(SELECT 1 FROM public.resume_versions v WHERE v.id=t.active_version_id AND v.status='READY'))) AND ($3::timestamptz IS NULL OR(t.created_at,t.id)<($3,$4::uuid)) ORDER BY t.created_at DESC,t.id DESC LIMIT $5`, candidateID, owner, at, id, limit+1)
	if err != nil {
		return view.ResumePage{}, err
	}
	defer rows.Close()
	var result view.ResumePage
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return view.ResumePage{}, err
		}
		if len(result.Resumes) == limit {
			last := result.Resumes[limit-1]
			result.Next = &view.Cursor{CreatedAt: last.CreatedAt, ID: last.ID}
			break
		}
		var item resume.State
		if err := json.Unmarshal(raw, &item); err != nil {
			return view.ResumePage{}, err
		}
		result.Resumes = append(result.Resumes, item)
	}
	return result, pgutil.Error("list resumes", rows.Err())
}
