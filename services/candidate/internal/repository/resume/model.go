package resume

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
)

type row struct{ State domain.State }

const columns = `t.id,t.candidate_id,t.title,t.language,t.lifecycle,t.active_version_id,t.version,t.created_at,t.updated_at`
