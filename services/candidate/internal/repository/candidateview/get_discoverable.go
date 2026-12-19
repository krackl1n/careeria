package candidateview

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
)

func (r *PostgresReader) GetDiscoverable(ctx context.Context, id uuid.UUID) (view.Document, error) {
	var result view.Document
	const query = `
SELECT p.id,
       p.identity_id,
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
	source := r.client.Executor(ctx).QueryRow(ctx, query, id)
	row, err := scanCard(source)
	if err != nil {
		return view.Document{}, apperr.Wrap("candidateview.GetDiscoverable", err)
	}

	cards := []view.Card{toCard(row)}
	if err := r.loadCardCollections(ctx, cards); err != nil {
		return view.Document{}, apperr.Wrap("candidateview.GetDiscoverable", err)
	}

	result.Card = cards[0]
	result.IdentityID = row.IdentityID
	experiences, err := r.experiences(ctx, id)
	if err != nil {
		return view.Document{}, apperr.Wrap("candidateview.GetDiscoverable", err)
	}

	for _, item := range experiences {
		result.Experiences = append(result.Experiences, view.Experience{
			ID:          item.ID,
			CandidateID: item.CandidateID,
			Details:     item.Employment,
			Version:     item.Version,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
		})
	}

	educations, err := r.educations(ctx, id)
	if err != nil {
		return view.Document{}, apperr.Wrap("candidateview.GetDiscoverable", err)
	}

	for _, item := range educations {
		result.Educations = append(result.Educations, view.Education{
			ID:          item.ID,
			CandidateID: item.CandidateID,
			Details:     item.Studies,
			Version:     item.Version,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
		})
	}

	return result, nil
}
