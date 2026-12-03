package candidateview

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	view "github.com/krackl1n/careeria/services/candidate/internal/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func (r *PostgresReader) GetOwn(ctx context.Context, identityID uuid.UUID) (view.OwnProfile, error) {
	var result view.OwnProfile
	err := r.transactions.Do(ctx, func(txCtx context.Context) error {
		const query = `
SELECT p.id,
       p.identity_id,
       p.display_name,
       p.headline,
       p.about,
       p.location,
       p.timezone,
       p.lifecycle,
       p.search_status,
       p.visibility,
       p.contact_visibility,
       p.version,
       p.created_at,
       p.updated_at,
       ss.version,
       ss.created_at,
       ss.updated_at,
       cp.desired_roles,
       cp.seniority_levels,
       cp.employment_types,
       cp.work_formats,
       cp.preferred_locations,
       cp.willing_to_relocate,
       (cp.compensation_min * 100)::bigint,
       (cp.compensation_max * 100)::bigint,
       cp.compensation_currency,
       cp.compensation_period,
       cp.version,
       cp.created_at,
       cp.updated_at,
       rp.primary_resume_id,
       rp.version,
       rp.created_at,
       rp.updated_at
FROM public.candidate_profiles p
JOIN public.candidate_skill_sets ss ON ss.candidate_id = p.id
JOIN public.career_preferences cp ON cp.candidate_id = p.id
JOIN public.candidate_resume_preferences rp ON rp.candidate_id = p.id
WHERE p.identity_id = $1
`
		p := &result.Profile
		plan := &result.Preferences.CareerPlan
		var minimum pgtype.Int8
		var maximum pgtype.Int8
		var primary pgtype.UUID
		err := r.client.Executor(txCtx).QueryRow(txCtx, query, identityID).Scan(
			&p.ID,
			&p.IdentityID,
			&p.Presentation.DisplayName,
			&p.Presentation.Headline,
			&p.Presentation.About,
			&p.Presentation.Location,
			&p.Presentation.Timezone,
			&p.Lifecycle,
			&p.SearchStatus,
			&p.Visibility,
			&p.ContactVisibility,
			&p.Version,
			&p.CreatedAt,
			&p.UpdatedAt,
			&result.Skills.Version,
			&result.Skills.CreatedAt,
			&result.Skills.UpdatedAt,
			&plan.DesiredRoles,
			&plan.SeniorityLevels,
			&plan.EmploymentTypes,
			&plan.WorkFormats,
			&plan.PreferredLocations,
			&plan.WillingToRelocate,
			&minimum,
			&maximum,
			&plan.Compensation.Currency,
			&plan.Compensation.Period,
			&result.Preferences.Version,
			&result.Preferences.CreatedAt,
			&result.Preferences.UpdatedAt,
			&primary,
			&result.ResumePreference.Version,
			&result.ResumePreference.CreatedAt,
			&result.ResumePreference.UpdatedAt,
		)
		if err != nil {
			return pgutil.Error("read own candidate profile", err)
		}

		result.Skills.CandidateID = p.ID
		result.Preferences.CandidateID = p.ID
		result.ResumePreference.CandidateID = p.ID
		result.ResumePreference.PrimaryResumeID = pgutil.UUID(primary)
		if minimum.Valid {
			v := preferences.Amount(minimum.Int64)
			plan.Compensation.Minimum = &v
		}

		if maximum.Valid {
			v := preferences.Amount(maximum.Int64)
			plan.Compensation.Maximum = &v
		}

		cards := []view.Card{{CandidateID: p.ID}}
		if err := r.loadCardCollections(txCtx, cards); err != nil {
			return err
		}

		p.Presentation.Links = cards[0].Details.Links
		result.Skills.Skills = cards[0].Skills
		result.Experiences, err = r.experiences(txCtx, p.ID)
		if err != nil {
			return err
		}

		result.Educations, err = r.educations(txCtx, p.ID)
		return err
	})
	return result, err
}
