package candidateprofile

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
)

func (s *Service) UpdateEducation(ctx context.Context, in command.UpdateEducation) (command.EducationResult, error) {
	var entity *education.Education
	version, err := s.childChange(ctx, in.Target, func(tx context.Context) error {
		var err error
		entity, err = s.deps.Educations.Get(tx, in.ID)
		if err != nil {
			return err
		}
		if entity.Snapshot().CandidateID != in.CandidateID {
			return domain.ErrNotFound
		}
		if err := entity.Update(in.ExpectedVersion, in.Details, s.deps.Core.Now()); err != nil {
			return err
		}
		if err := s.deps.Educations.Update(tx, entity, in.ExpectedVersion); err != nil {
			return err
		}
		return s.deps.Core.Event(tx, "EducationChanged", "Education", in.ID, entity.Snapshot().Version)
	})
	if err != nil {
		return command.EducationResult{}, err
	}
	return command.EducationResult{Education: entity, ProfileVersion: version}, nil
}
