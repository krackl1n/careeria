package candidateview

import (
	"context"

	"github.com/google/uuid"
	view "github.com/krackl1n/careeria/services/candidate/internal/readmodel"
)

func (r *PostgresReader) GetDiscoverable(ctx context.Context, id uuid.UUID) (view.Document, error) {
	var result view.Document
	err := r.transactions.Do(ctx, func(txCtx context.Context) error {
		const query = `
SELECT p.id,
       p.created_at,
       p.display_name,
       p.headline,
       p.about,
       p.location,
       p.timezone,
       p.search_status,
       cp.desired_roles,
       cp.seniority_levels,
       cp.employment_types,
       cp.work_formats,
       cp.preferred_locations,
       cp.willing_to_relocate,
       (cp.compensation_min * 100)::bigint,
       (cp.compensation_max * 100)::bigint,
       cp.compensation_currency,
       cp.compensation_period
FROM public.candidate_profiles p
JOIN public.career_preferences cp ON cp.candidate_id = p.id
WHERE p.id = $1
    AND p.lifecycle = 'ACTIVE'
    AND p.visibility = 'RECRUITERS'
`
		source := r.client.Executor(txCtx).QueryRow(txCtx, query, id)
		row, err := scanCard(source)
		if err != nil {
			return err
		}

		cards := []view.Card{toCard(row)}
		if err := r.loadCardCollections(txCtx, cards); err != nil {
			return err
		}

		result.Card = cards[0]
		experiences, err := r.experiences(txCtx, id)
		if err != nil {
			return err
		}

		for _, item := range experiences {
			result.Experiences = append(result.Experiences, view.Experience{
				ID:          item.ID,
				CandidateID: item.CandidateID,
				Details:     item.Employment,
				Revision:    item.Revision,
			})
		}

		educations, err := r.educations(txCtx, id)
		if err != nil {
			return err
		}

		for _, item := range educations {
			result.Educations = append(result.Educations, view.Education{
				ID:          item.ID,
				CandidateID: item.CandidateID,
				Details:     item.Studies,
				Revision:    item.Revision,
			})
		}

		return nil
	})
	return result, err
}
