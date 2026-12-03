package resumepreference

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
)

type row struct{ State domain.State }

const columns = `t.candidate_id,t.primary_resume_id,t.version,t.created_at,t.updated_at`
