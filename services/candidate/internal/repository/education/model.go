package education

import (
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/education"
)

type row struct {
	State domain.State
	Start *time.Time
	End   *time.Time
}

const columns = `t.id,t.candidate_id,t.institution,t.program,t.degree,t.field_of_study,t.started_on,t.ended_on,t.version,t.created_at,t.updated_at`
