package candidateprofile

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func (s *Service) RemoveEducation(ctx context.Context, in command.RemoveEducation) (int64, error) {
	return s.childChange(ctx, in.Target, func(tx context.Context) error {
		entity, err := s.deps.Educations.Get(tx, in.ID)
		if err != nil {
			return err
		}
		if entity.Snapshot().CandidateID != in.CandidateID {
			return domain.ErrNotFound
		}
		if in.ExpectedVersion != entity.Snapshot().Version {
			return domain.ErrConflict
		}
		if err := s.deps.Educations.Delete(tx, in.ID, in.CandidateID, in.ExpectedVersion); err != nil {
			return err
		}
		return s.deps.Core.Event(tx, "EducationChanged", "Education", in.ID, in.ExpectedVersion+1)
	})
}
