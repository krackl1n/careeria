package resume

import (
	"context"
	"errors"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) SetPrimaryResume(ctx context.Context, in dto.SetPrimaryResume) (dto.PrimaryResult, error) {
	var result dto.PrimaryResult
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		pv, err := s.guardProfile(txCtx, in.Target)
		if err != nil {
			return err
		}

		p, err := s.deps.Preferences.Get(txCtx, in.CandidateID)
		if err != nil {
			return err
		}

		before := p.Version
		if before != in.ExpectedVersion {
			return domain.ErrConflict
		}

		if in.ResumeID == nil {
			err = p.Clear(s.now())
		} else {
			r, e := s.ownedResume(txCtx, in.Target, *in.ResumeID)
			if e != nil {
				return e
			}

			rs := (*r)
			if rs.Version != in.ExpectedResumeVersion {
				return domain.ErrConflict
			}

			if rs.ActiveVersionID == nil {
				return domain.ErrState
			}

			v, e := s.deps.Versions.Get(txCtx, *rs.ActiveVersionID)
			if e != nil {
				return e
			}

			if v.Version != in.ExpectedDocumentVersion {
				return domain.ErrConflict
			}

			err = p.SetPrimary(r, v, s.now())
		}

		if err != nil {
			return err
		}

		result = dto.PrimaryResult{
			Preference:     p,
			ProfileVersion: pv,
		}
		if p.Version == before {
			result.ProfileVersion = in.ExpectedProfileVersion
			return errNoChange
		}

		if err := s.deps.Preferences.Update(txCtx, p, in.ExpectedVersion); err != nil {
			return err
		}

		return s.recordEvent(txCtx, events.NewPrimaryResumeChanged, in.CandidateID, p.Version)
	})
	if errors.Is(err, errNoChange) {
		return result, nil
	}

	if err != nil {
		return dto.PrimaryResult{}, err
	}

	return result, nil
}
