package candidateprofile

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func (s *Service) RemoveExperience(ctx context.Context, in command.RemoveExperience) (int64, error) {
	return s.childChange(ctx, in.Target, func(tx context.Context) error {
		entity, err := s.deps.Experiences.Get(tx, in.ID)
		if err != nil {
			return err
		}
		if entity.Snapshot().CandidateID != in.CandidateID {
			return domain.ErrNotFound
		}
		if in.ExpectedVersion != entity.Snapshot().Version {
			return domain.ErrConflict
		}
		if err := s.deps.Experiences.Delete(tx, in.ID, in.CandidateID, in.ExpectedVersion); err != nil {
			return err
		}
		return s.deps.Core.Event(tx, "ExperienceChanged", "Experience", in.ID, in.ExpectedVersion+1)
	})
}
