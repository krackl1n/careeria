package candidateprofile

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

func (s *Service) SetSkills(ctx context.Context, in command.SetSkills) (command.SkillsResult, error) {
	if len(in.Skills) > s.limits.Skills {
		return command.SkillsResult{}, domain.ErrInvalid
	}
	var result *skillset.SkillSet
	version, err := s.childChange(ctx, in.Target, func(tx context.Context) error {
		entity, err := s.deps.Skills.Get(tx, in.CandidateID)
		if err != nil {
			return err
		}
		if err := entity.Replace(in.ExpectedVersion, in.Skills, s.deps.Core.Now()); err != nil {
			return err
		}
		if err := s.deps.Skills.Update(tx, entity, in.ExpectedVersion); err != nil {
			return err
		}
		result = entity
		return s.deps.Core.Event(tx, "CandidateSkillsChanged", "CandidateSkillSet", in.CandidateID, entity.Snapshot().Version)
	})
	if err != nil {
		return command.SkillsResult{}, err
	}
	return command.SkillsResult{Skills: result, ProfileVersion: version}, nil
}
