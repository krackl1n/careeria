package profile

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

type row struct {
	State      domain.State
	Collection []byte
}

const columns = `t.id,t.identity_id,t.display_name,t.headline,t.about,t.location,t.timezone,t.lifecycle,t.search_status,t.visibility,t.contact_visibility,t.version,t.created_at,t.updated_at,COALESCE((SELECT jsonb_agg(jsonb_build_object('Label',label,'URL',url) ORDER BY position) FROM public.candidate_profile_links WHERE candidate_id=t.id),'[]'::jsonb)`
