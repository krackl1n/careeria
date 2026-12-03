package experience

import (
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
)

type row struct {
	State domain.State
	Start *time.Time
	End   *time.Time
}

const columns = `t.id,t.candidate_id,t.company_name,t.company_id,t.title,t.description,t.started_on,t.ended_on,t.version,t.created_at,t.updated_at`
