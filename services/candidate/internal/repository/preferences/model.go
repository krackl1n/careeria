package preferences

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
)

type row struct {
	State   domain.State
	Minimum *int64
	Maximum *int64
}

const columns = `t.candidate_id,t.desired_roles,t.seniority_levels,t.employment_types,t.work_formats,t.preferred_locations,t.willing_to_relocate,(t.compensation_min*100)::bigint,(t.compensation_max*100)::bigint,t.compensation_currency,t.compensation_period,t.version,t.created_at,t.updated_at`
