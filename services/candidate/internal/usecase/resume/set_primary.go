package resume

import (
	"context"
	"errors"
	"time"

	uuid "github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	resumepreference "github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
)

type PrimaryResult struct {
	Preference     *resumepreference.Preference
	ProfileVersion int64
}

func (s *Service) SetPrimaryResume(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	resumeID *uuid.UUID,
	expectedVersion int64,
	expectedResumeVersion int64,
	expectedDocumentVersion int64,
) (PrimaryResult, error) {
	var result PrimaryResult
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		pv, err := s.deps.Access.Guard(txCtx, actorID, candidateID, expectedProfileVersion)
		if err != nil {
			return err
		}

		p, err := s.deps.Preferences.Get(txCtx, candidateID)
		if err != nil {
			return err
		}

		before := p.Version
		if err := p.ExpectVersion(expectedVersion); err != nil {
			return err
		}

		if resumeID == nil {
			err = p.Clear(s.deps.Clock.Now().UTC().Truncate(time.Microsecond))
		} else {
			r, e := s.deps.Access.Resume(txCtx, actorID, candidateID, *resumeID)
			if e != nil {
				return e
			}

			if err := r.ExpectVersion(expectedResumeVersion); err != nil {
				return err
			}

			activeID, e := r.ActiveVersion()
			if e != nil {
				return e
			}
			v, e := s.deps.Versions.Get(txCtx, activeID)
			if e != nil {
				return e
			}

			if err := v.ExpectVersion(expectedDocumentVersion); err != nil {
				return err
			}

			err = p.SetPrimary(r, v, s.deps.Clock.Now().UTC().Truncate(time.Microsecond))
		}

		if err != nil {
			return err
		}

		result = PrimaryResult{
			Preference:     p,
			ProfileVersion: pv,
		}
		if p.Version == before {
			result.ProfileVersion = expectedProfileVersion
			return errNoChange
		}

		if err := s.deps.Preferences.Update(txCtx, p, expectedVersion); err != nil {
			return err
		}

		return s.deps.Events.Publish(txCtx, "PrimaryResumeChanged", candidateID, p.Version)
	})
	if errors.Is(err, errNoChange) {
		return result, nil
	}

	if err != nil {
		return PrimaryResult{}, apperr.Wrap("resume.SetPrimaryResume", err)
	}

	return result, nil
}
