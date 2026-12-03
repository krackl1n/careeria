package candidateprofile

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
)

func (s *Service) UpdateExperience(ctx context.Context, in command.UpdateExperience) (command.ExperienceResult, error) {
	var entity *experience.Experience
	version, err := s.childChange(ctx, in.Target, func(tx context.Context) error {
		var err error
		entity, err = s.deps.Experiences.Get(tx, in.ID)
		if err != nil {
			return err
		}
		if entity.Snapshot().CandidateID != in.CandidateID {
			return domain.ErrNotFound
		}
		if err := entity.Update(in.ExpectedVersion, in.Details, s.deps.Core.Now()); err != nil {
			return err
		}
		if err := s.deps.Experiences.Update(tx, entity, in.ExpectedVersion); err != nil {
			return err
		}
		return s.deps.Core.Event(tx, "ExperienceChanged", "Experience", in.ID, entity.Snapshot().Version)
	})
	if err != nil {
		return command.ExperienceResult{}, err
	}
	return command.ExperienceResult{Experience: entity, ProfileVersion: version}, nil
}
