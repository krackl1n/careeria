package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) SetSkills(ctx context.Context, in dto.SetSkills) (dto.SkillsResult, error) {
	var result *skillset.SkillSet
	version, err := s.childChange(ctx, in.Target, func(txCtx context.Context) error {
		entity, err := s.deps.Skills.Get(txCtx, in.CandidateID)
		if err != nil {
			return err
		}

		if err := entity.SetSkills(in.Skills, s.now()); err != nil {
			return err
		}

		if err := s.deps.Skills.Update(txCtx, entity, in.ExpectedVersion); err != nil {
			return err
		}

		result = entity
		return s.recordEvent(txCtx, events.NewCandidateSkillsChanged, in.CandidateID, entity.Version)
	})
	if err != nil {
		return dto.SkillsResult{}, err
	}

	return dto.SkillsResult{
		Skills:         result,
		ProfileVersion: version,
	}, nil
}
