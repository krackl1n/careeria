package candidateview

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresReader) loadCardCollections(ctx context.Context, cards []view.Card) error {
	if len(cards) == 0 {
		return nil
	}

	ids := make([]uuid.UUID, len(cards))
	positions := make(map[uuid.UUID]int, len(cards))
	for i := range cards {
		ids[i] = cards[i].CandidateID
		positions[ids[i]] = i
	}

	const linksQuery = `
SELECT candidate_id,
       label,
       url
FROM public.candidate_profile_links
WHERE candidate_id = ANY($1::UUID[])
ORDER BY candidate_id,
         POSITION
`
	rows, err := r.client.Executor(ctx).Query(ctx, linksQuery, ids)
	if err != nil {
		return repository.Errors.Translate("read candidate links", err)
	}

	for rows.Next() {
		var id uuid.UUID
		var link profile.Link
		if err := rows.Scan(&id, &link.Label, &link.URL); err != nil {
			rows.Close()
			return repository.Errors.Translate("read candidate collections", err)
		}

		i := positions[id]
		cards[i].Details.Links = append(cards[i].Details.Links, link)
	}

	err = rows.Err()
	rows.Close()
	if err != nil {
		return repository.Errors.Translate("read candidate links", err)
	}

	const skillsQuery = `
SELECT candidate_id,
       skill_key,
       display_name,
       self_assessed_level
FROM public.candidate_skills
WHERE candidate_id = ANY($1::UUID[])
ORDER BY candidate_id,
         skill_key
`
	rows, err = r.client.Executor(ctx).Query(ctx, skillsQuery, ids)
	if err != nil {
		return repository.Errors.Translate("read candidate skills", err)
	}

	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var skill skillset.Skill
		if err := rows.Scan(
			&id,
			&skill.Key,
			&skill.DisplayName,
			&skill.SelfAssessedLevel,
		); err != nil {
			return repository.Errors.Translate("read candidate collections", err)
		}

		i := positions[id]
		cards[i].Skills = append(cards[i].Skills, skill)
	}

	return repository.Errors.Translate("read candidate skills", rows.Err())
}
