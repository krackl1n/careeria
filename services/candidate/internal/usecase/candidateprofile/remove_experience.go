package candidateprofile

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) RemoveExperience(ctx context.Context, in dto.RemoveExperience) (int64, error) {
	return s.childChange(ctx, in.Target, func(txCtx context.Context) error {
		entity, err := s.deps.Experiences.Get(txCtx, in.ID)
		if err != nil {
			return err
		}

		if entity.CandidateID != in.CandidateID {
			return domain.ErrNotFound
		}

		if in.ExpectedVersion != entity.Version {
			return domain.ErrConflict
		}

		if err := s.deps.Experiences.Delete(txCtx, in.ID, in.CandidateID, in.ExpectedVersion); err != nil {
			return err
		}

		return s.recordEvent(txCtx, events.NewExperienceChanged, in.ID, in.ExpectedVersion+1)
	})
}
