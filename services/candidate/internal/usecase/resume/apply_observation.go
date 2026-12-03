package resume

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
	file "github.com/krackl1n/careeria/services/candidate/internal/file"
)

func (s *Service) applyObservation(ctx context.Context, target dto.Target, id uuid.UUID, expected int64, o file.Observation, background bool) (dto.UploadResult, error) {
	var result dto.UploadResult
	var stateErr error
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		p, err := s.ownedProfile(txCtx, target.ActorID, target.CandidateID)
		if err != nil {
			return err
		}

		v, r, err := s.ownedVersion(txCtx, target, id)
		if err != nil {
			return err
		}

		vs, rs := (*v), (*r)
		if err := s.validateObservation(o, (*p), vs); err != nil {
			return err
		}

		result = dto.UploadResult{
			Resume:         r,
			Version:        v,
			ProfileVersion: p.Version,
		}
		terminal := vs.Status != resumeversion.Uploading && vs.Status != resumeversion.Checking
		if terminal && vs.Status != resumeversion.Ready || rs.Lifecycle == resumedom.Deleted {
			if err := s.scheduleCleanup(txCtx, target.CandidateID, vs, &o.FileID, "LATE_RESPONSE"); err != nil {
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
			p, err = s.deps.Profiles.Lock(txCtx, target.CandidateID)
			if err != nil {
				return err
			}

			pv = p.Version
		} else if p.Lifecycle != profile.Active {
			before := v.Version
			if err := v.Cancel(s.now()); err != nil {
				return err
			}

			if err := s.deps.Versions.Update(txCtx, v, before); err != nil {
				return err
			}

			if err := s.scheduleCleanup(txCtx, target.CandidateID, (*v), &o.FileID, "ARCHIVED"); err != nil {
				return err
			}

			if err := s.recordEvent(txCtx, events.NewResumeVersionCancelled, id, v.Version); err != nil {
				return err
			}

			stateErr = domain.ErrState
			return nil
		} else {
			guard := target
			guard.ExpectedProfileVersion = p.Version
			if expected > 0 {
				guard.ExpectedProfileVersion = target.ExpectedProfileVersion
			}

			pv, err = s.guardProfile(txCtx, guard)
			if err != nil {
				return err
			}
		}

		v, r, err = s.ownedVersion(txCtx, target, id)
		if err != nil {
			return err
		}

		vs, rs = (*v), (*r)
		if rs.Lifecycle != resumedom.Active {
			return domain.ErrState
		}

		if vs.Status != resumeversion.Uploading && vs.Status != resumeversion.Checking {
			return domain.ErrConflict
		}

		if expected > 0 && vs.Version != expected {
			return domain.ErrConflict
		}

		result = dto.UploadResult{
			Resume:         r,
			Version:        v,
			ProfileVersion: pv,
		}
		before := vs.Version
		if err := s.transitionObservation(txCtx, v, o); err != nil {
			return err
		}

		if v.Version == before {
			result.ProfileVersion = p.Version
			return errNoChange
		}

		if p.Lifecycle == profile.Active && v.Status == resumeversion.Ready && r.ActiveVersionID == nil {
			rv := r.Version
			if err := r.ActivateVersion(v, s.now()); err != nil {
				return err
			}

			if err := s.deps.Resumes.Update(txCtx, r, rv); err != nil {
				return err
			}

			if err := s.recordEvent(txCtx, events.NewResumeActiveVersionChanged, rs.ID, r.Version); err != nil {
				return err
			}
		}

		if v.Status == resumeversion.Rejected || v.Status == resumeversion.Expired {
			if err := s.scheduleCleanup(txCtx, target.CandidateID, (*v), nil, "UPLOAD_FAILED"); err != nil {
				return err
			}
		}

		kind := events.NewResumeVersionChanged
		if v.Status == resumeversion.Ready {
			kind = events.NewResumeVersionReady
		}

		return s.recordEvent(txCtx, kind, id, v.Version)
	})
	if errors.Is(err, errNoChange) {
		return result, nil
	}

	if err != nil {
		return dto.UploadResult{}, err
	}

	return result, stateErr
}
