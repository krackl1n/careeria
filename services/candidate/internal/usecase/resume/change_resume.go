package resume

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
)

func (s *Service) changeResume(ctx context.Context, target command.Target, id uuid.UUID, expected int64, event string, change func(context.Context, *resumedom.Resume) error) (command.ResumeResult, error) {
	var result command.ResumeResult
	err := s.deps.Core.Transactions.Do(ctx, func(tx context.Context) error {
		version, err := s.deps.Core.Guard(tx, target)
		if err != nil {
			return err
		}
		r, err := s.ownedResume(tx, target, id)
		if err != nil {
			return err
		}
		if r.Snapshot().Version != expected {
			return domain.ErrConflict
		}
		before := r.Snapshot().Version
		if err := change(tx, r); err != nil {
			return err
		}
		result = command.ResumeResult{Resume: r, ProfileVersion: version}
		if r.Snapshot().Version == before {
			result.ProfileVersion = target.ExpectedProfileVersion
			return errNoChange
		}
		if err := s.deps.Resumes.Update(tx, r, expected); err != nil {
			return err
		}
		return s.deps.Core.Event(tx, event, "Resume", id, r.Snapshot().Version)
	})
	if errors.Is(err, errNoChange) {
		return result, nil
	}
	if err != nil {
		return command.ResumeResult{}, err
	}
	return result, nil
}
