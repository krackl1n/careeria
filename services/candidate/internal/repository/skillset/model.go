package skillset

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

type row struct {
	State      domain.State
	Collection []byte
}

const columns = `t.candidate_id,t.version,t.created_at,t.updated_at,COALESCE((SELECT jsonb_agg(jsonb_build_object('Key',skill_key,'DisplayName',display_name,'SelfAssessedLevel',self_assessed_level) ORDER BY skill_key) FROM public.candidate_skills WHERE candidate_id=t.candidate_id),'[]'::jsonb)`
