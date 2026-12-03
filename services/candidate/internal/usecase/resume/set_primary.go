package resume

import (
	"context"
	"errors"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func (s *Service) SetPrimaryResume(ctx context.Context, in command.SetPrimaryResume) (command.PrimaryResult, error) {
	var result command.PrimaryResult
	err := s.deps.Core.Transactions.Do(ctx, func(tx context.Context) error {
		pv, err := s.deps.Core.Guard(tx, in.Target)
		if err != nil {
			return err
		}
		p, err := s.deps.Preferences.Get(tx, in.CandidateID)
		if err != nil {
			return err
		}
		before := p.Snapshot().Version
		if in.ResumeID == nil {
			err = p.Clear(in.ExpectedVersion, s.deps.Core.Now())
		} else {
			r, e := s.ownedResume(tx, in.Target, *in.ResumeID)
			if e != nil {
				return e
			}
			rs := r.Snapshot()
			if rs.Version != in.ExpectedResumeVersion {
				return domain.ErrConflict
			}
			if rs.ActiveVersionID == nil {
				return domain.ErrState
			}
			v, e := s.deps.Versions.Get(tx, *rs.ActiveVersionID)
			if e != nil {
				return e
			}
			if v.Snapshot().Version != in.ExpectedDocumentVersion {
				return domain.ErrConflict
			}
			err = p.SetPrimary(in.ExpectedVersion, r, v, s.deps.Core.Now())
		}
		if err != nil {
			return err
		}
		result = command.PrimaryResult{Preference: p, ProfileVersion: pv}
		if p.Snapshot().Version == before {
			result.ProfileVersion = in.ExpectedProfileVersion
			return errNoChange
		}
		if err := s.deps.Preferences.Update(tx, p, in.ExpectedVersion); err != nil {
			return err
		}
		return s.deps.Core.Event(tx, "PrimaryResumeChanged", "CandidateResumePreference", in.CandidateID, p.Snapshot().Version)
	})
	if errors.Is(err, errNoChange) {
		return result, nil
	}
	if err != nil {
		return command.PrimaryResult{}, err
	}
	return result, nil
}
