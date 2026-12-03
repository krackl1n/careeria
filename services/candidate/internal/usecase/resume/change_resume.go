package resume

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) changeResume(ctx context.Context, target dto.Target, id uuid.UUID, expected int64, factory events.Factory, change func(context.Context, *resumedom.Resume) error) (dto.ResumeResult, error) {
	var result dto.ResumeResult
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		version, err := s.guardProfile(txCtx, target)
		if err != nil {
			return err
		}

		r, err := s.ownedResume(txCtx, target, id)
		if err != nil {
			return err
		}

		if r.Version != expected {
			return domain.ErrConflict
		}

		before := r.Version
		if err := change(txCtx, r); err != nil {
			return err
		}

		result = dto.ResumeResult{
			Resume:         r,
			ProfileVersion: version,
		}
		if r.Version == before {
			result.ProfileVersion = target.ExpectedProfileVersion
			return errNoChange
		}

		if err := s.deps.Resumes.Update(txCtx, r, expected); err != nil {
			return err
		}

		return s.recordEvent(txCtx, factory, id, r.Version)
	})
	if errors.Is(err, errNoChange) {
		return result, nil
	}

	if err != nil {
		return dto.ResumeResult{}, err
	}

	return result, nil
}
