package candidateview

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

// This reader filters privacy. The use case still must check per-resource OpenFGA access.
func (r *PostgresReader) GetDiscoverable(ctx context.Context, id uuid.UUID) (view.Document, error) {
	var raw []byte
	err := r.client.Executor(ctx).QueryRow(ctx, `SELECT jsonb_build_object('Card',jsonb_build_object('CandidateID',p.id,'Details',jsonb_build_object('DisplayName',p.display_name,'Headline',p.headline,'About',p.about,'Location',p.location,'Timezone',p.timezone,'Links',COALESCE((SELECT jsonb_agg(jsonb_build_object('Label',label,'URL',url) ORDER BY position) FROM public.candidate_profile_links WHERE candidate_id=p.id),'[]'::jsonb)),'SearchStatus',p.search_status,'Skills',COALESCE((SELECT COALESCE((SELECT jsonb_agg(jsonb_build_object('Key',skill_key,'DisplayName',display_name,'SelfAssessedLevel',self_assessed_level) ORDER BY skill_key) FROM public.candidate_skills WHERE candidate_id=ss.candidate_id),'[]'::jsonb) FROM public.candidate_skill_sets ss WHERE ss.candidate_id=p.id),'[]'::jsonb),'Preferences',(SELECT jsonb_build_object('DesiredRoles',cp.desired_roles,'SeniorityLevels',cp.seniority_levels,'EmploymentTypes',cp.employment_types,'WorkFormats',cp.work_formats,'PreferredLocations',cp.preferred_locations,'WillingToRelocate',cp.willing_to_relocate,'Compensation',jsonb_build_object('Minimum',(cp.compensation_min*100)::bigint,'Maximum',(cp.compensation_max*100)::bigint,'Currency',cp.compensation_currency,'Period',cp.compensation_period)) FROM public.career_preferences cp WHERE cp.candidate_id=p.id)),'Experiences',COALESCE((SELECT jsonb_agg(jsonb_build_object('ID',t.id,'CandidateID',t.candidate_id,'Details',jsonb_build_object('CompanyName',t.company_name,'CompanyID',t.company_id,'Title',t.title,'Description',t.description,'StartedOn',CASE WHEN t.started_on IS NULL THEN NULL ELSE jsonb_build_object('Year',extract(year FROM t.started_on),'Month',extract(month FROM t.started_on),'Day',extract(day FROM t.started_on)) END,'EndedOn',CASE WHEN t.ended_on IS NULL THEN NULL ELSE jsonb_build_object('Year',extract(year FROM t.ended_on),'Month',extract(month FROM t.ended_on),'Day',extract(day FROM t.ended_on)) END),'Version',t.version,'CreatedAt',t.created_at,'UpdatedAt',t.updated_at) ORDER BY t.started_on DESC NULLS LAST,t.id) FROM public.work_experiences t WHERE t.candidate_id=p.id),'[]'::jsonb),'Educations',COALESCE((SELECT jsonb_agg(jsonb_build_object('ID',t.id,'CandidateID',t.candidate_id,'Details',jsonb_build_object('Institution',t.institution,'Program',t.program,'Degree',t.degree,'FieldOfStudy',t.field_of_study,'StartedOn',CASE WHEN t.started_on IS NULL THEN NULL ELSE jsonb_build_object('Year',extract(year FROM t.started_on),'Month',extract(month FROM t.started_on),'Day',extract(day FROM t.started_on)) END,'EndedOn',CASE WHEN t.ended_on IS NULL THEN NULL ELSE jsonb_build_object('Year',extract(year FROM t.ended_on),'Month',extract(month FROM t.ended_on),'Day',extract(day FROM t.ended_on)) END),'Version',t.version,'CreatedAt',t.created_at,'UpdatedAt',t.updated_at) ORDER BY t.started_on DESC NULLS LAST,t.id) FROM public.educations t WHERE t.candidate_id=p.id),'[]'::jsonb)) FROM public.candidate_profiles p WHERE p.id=$1 AND p.lifecycle='ACTIVE' AND p.visibility='RECRUITERS'`, id).Scan(&raw)
	if err != nil {
		return view.Document{}, pgutil.Error("read candidate document", err)
	}
	var result view.Document
	err = json.Unmarshal(raw, &result)
	return result, pgutil.Error("decode candidate document", err)
}
