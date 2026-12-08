package candidateprofile

import (
	"context"
	"time"

	uuid "github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

type SkillsResult struct {
	Skills         *skillset.SkillSet
	ProfileVersion int64
}

func (s *Service) SetSkills(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	expectedVersion int64,
	skills []skillset.Skill,
) (SkillsResult, error) {
	var result *skillset.SkillSet
	var version int64
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		guardVersion, guardErr := s.deps.Access.Guard(txCtx, actorID, candidateID, expectedProfileVersion)
		if guardErr != nil {
			return guardErr
		}

		entity, err := s.deps.Skills.Get(txCtx, candidateID)
		if err != nil {
			return err
		}

		if err := entity.ExpectVersion(expectedVersion); err != nil {
			return err
		}

		if err := entity.SetSkills(skills, s.deps.Clock.Now().UTC().Truncate(time.Microsecond)); err != nil {
			return err
		}

		if err := s.deps.Skills.Update(txCtx, entity, expectedVersion); err != nil {
			return err
		}

		result = entity
		if eventErr := s.deps.Events.Publish(txCtx, "CandidateSkillsChanged", candidateID, entity.Version); eventErr != nil {
			return eventErr
		}
		version = guardVersion
		return nil

	})
	if err != nil {
		return SkillsResult{}, apperr.Wrap("candidateprofile.SetSkills", err)
	}

	return SkillsResult{
		Skills:         result,
		ProfileVersion: version,
	}, nil
}
