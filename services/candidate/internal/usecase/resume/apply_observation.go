package resume

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/file"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) applyObservation(ctx context.Context, target command.Target, id uuid.UUID, expected int64, o file.Observation, background bool) (command.UploadResult, error) {
	var result command.UploadResult
	var stateErr error
	err := s.deps.Core.Transactions.Do(ctx, func(tx context.Context) error {
		p, err := s.deps.Core.OwnedProfile(tx, target.ActorID, target.CandidateID)
		if err != nil {
			return err
		}
		v, r, err := s.ownedVersion(tx, target, id)
		if err != nil {
			return err
		}
		vs, rs := v.Snapshot(), r.Snapshot()
		if err := s.validateObservation(o, p.Snapshot(), vs); err != nil {
			return err
		}
		result = command.UploadResult{Resume: r, Version: v, ProfileVersion: p.Snapshot().Version}
		terminal := vs.Status != resumeversion.Uploading && vs.Status != resumeversion.Checking
		if terminal && vs.Status != resumeversion.Ready || rs.Lifecycle == resumedom.Deleted {
			if err := s.scheduleCleanup(tx, target.CandidateID, vs, &o.FileID, "LATE_RESPONSE"); err != nil {
				return err
			}
			stateErr = domain.ErrState
			return nil
		}
		if vs.Status == resumeversion.Ready {
			if vs.FileID == nil || *vs.FileID != o.FileID || (o.Status == resumeversion.Ready && (vs.Verified == nil || *vs.Verified != *o.Metadata)) {
				return domain.ErrDependency
			}
			return nil
		}
		if expected > 0 && vs.Version != expected {
			return domain.ErrConflict
		}
		var pv int64
		if background {
			p, err = s.deps.Core.Profiles.Lock(tx, target.CandidateID)
			if err != nil {
				return err
			}
			pv = p.Snapshot().Version
		} else if p.Snapshot().Lifecycle != profile.Active {
			before := v.Snapshot().Version
			if err := v.Cancel(before, s.deps.Core.Now()); err != nil {
				return err
			}
			if err := s.deps.Versions.Update(tx, v, before); err != nil {
				return err
			}
			if err := s.scheduleCleanup(tx, target.CandidateID, v.Snapshot(), &o.FileID, "ARCHIVED"); err != nil {
				return err
			}
			if err := s.deps.Core.Event(tx, "ResumeVersionCancelled", "ResumeVersion", id, v.Snapshot().Version); err != nil {
				return err
			}
			stateErr = domain.ErrState
			return nil
		} else {
			guard := target
			guard.ExpectedProfileVersion = p.Snapshot().Version
			if expected > 0 {
				guard.ExpectedProfileVersion = target.ExpectedProfileVersion
			}
			pv, err = s.deps.Core.Guard(tx, guard)
			if err != nil {
				return err
			}
		}
		// Re-read after the profile lock: cancellation can race independently of the guard.
		v, r, err = s.ownedVersion(tx, target, id)
		if err != nil {
			return err
		}
		vs, rs = v.Snapshot(), r.Snapshot()
		if rs.Lifecycle != resumedom.Active {
			return domain.ErrState
		}
		if vs.Status != resumeversion.Uploading && vs.Status != resumeversion.Checking {
			return domain.ErrConflict
		}
		if expected > 0 && vs.Version != expected {
			return domain.ErrConflict
		}
		result = command.UploadResult{Resume: r, Version: v, ProfileVersion: pv}
		before := vs.Version
		if err := s.transitionObservation(tx, v, o); err != nil {
			return err
		}
		if v.Snapshot().Version == before {
			result.ProfileVersion = p.Snapshot().Version
			return errNoChange
		}
		if p.Snapshot().Lifecycle == profile.Active && v.Snapshot().Status == resumeversion.Ready && r.Snapshot().ActiveVersionID == nil {
			rv := r.Snapshot().Version
			if err := r.ActivateVersion(rv, v, s.deps.Core.Now()); err != nil {
				return err
			}
			if err := s.deps.Resumes.Update(tx, r, rv); err != nil {
				return err
			}
			if err := s.deps.Core.Event(tx, "ResumeActiveVersionChanged", "Resume", rs.ID, r.Snapshot().Version); err != nil {
				return err
			}
		}
		if v.Snapshot().Status == resumeversion.Rejected || v.Snapshot().Status == resumeversion.Expired {
			if err := s.scheduleCleanup(tx, target.CandidateID, v.Snapshot(), nil, "UPLOAD_FAILED"); err != nil {
				return err
			}
		}
		kind := "ResumeVersionChanged"
		if v.Snapshot().Status == resumeversion.Ready {
			kind = "ResumeVersionReady"
		}
		return s.deps.Core.Event(tx, kind, "ResumeVersion", id, v.Snapshot().Version)
	})
	if errors.Is(err, errNoChange) {
		return result, nil
	}
	if err != nil {
		return command.UploadResult{}, err
	}
	return result, stateErr
}
