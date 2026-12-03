package candidateprofile

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) UpdateEducation(ctx context.Context, in dto.UpdateEducation) (dto.EducationResult, error) {
	var entity *education.Education
	version, err := s.childChange(ctx, in.Target, func(txCtx context.Context) error {
		var err error
		entity, err = s.deps.Educations.Get(txCtx, in.ID)
		if err != nil {
			return err
		}

		if entity.CandidateID != in.CandidateID {
			return domain.ErrNotFound
		}

		if err := entity.ReviseStudies(in.Details, s.now()); err != nil {
			return err
		}

		if err := s.deps.Educations.Update(txCtx, entity, in.ExpectedVersion); err != nil {
			return err
		}

		return s.recordEvent(txCtx, events.NewEducationChanged, in.ID, entity.Version)
	})
	if err != nil {
		return dto.EducationResult{}, err
	}

	return dto.EducationResult{
		Education:      entity,
		ProfileVersion: version,
	}, nil
}
