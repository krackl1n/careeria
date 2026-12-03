package candidateprofile

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) UpdateExperience(ctx context.Context, in dto.UpdateExperience) (dto.ExperienceResult, error) {
	var entity *experience.Experience
	version, err := s.childChange(ctx, in.Target, func(txCtx context.Context) error {
		var err error
		entity, err = s.deps.Experiences.Get(txCtx, in.ID)
		if err != nil {
			return err
		}

		if entity.CandidateID != in.CandidateID {
			return domain.ErrNotFound
		}

		if err := entity.CorrectEmployment(in.Details, s.now()); err != nil {
			return err
		}

		if err := s.deps.Experiences.Update(txCtx, entity, in.ExpectedVersion); err != nil {
			return err
		}

		return s.recordEvent(txCtx, events.NewExperienceChanged, in.ID, entity.Version)
	})
	if err != nil {
		return dto.ExperienceResult{}, err
	}

	return dto.ExperienceResult{
		Experience:     entity,
		ProfileVersion: version,
	}, nil
}
