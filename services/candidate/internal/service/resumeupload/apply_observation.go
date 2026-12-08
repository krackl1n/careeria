package resumeupload

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	file "github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	upload "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeupload"
)

func (s *Service) Apply(
	ctx context.Context,
	actorID, candidateID uuid.UUID,
	profileExpected int64,
	id uuid.UUID,
	expected int64,
	o file.Observation,
	background bool,
) (upload.Upload, error) {
	var result upload.Upload
	var stateErr error
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		p, err := s.deps.Access.Profile(txCtx, actorID, candidateID)
		if err != nil {
			return err
		}

		v, r, err := s.deps.Access.Version(txCtx, actorID, candidateID, id)
		if err != nil {
			return err
		}

		vs, rs := (*v), (*r)

		result = upload.Upload{
			Resume:         r,
			Version:        v,
			ProfileVersion: p.Version,
		}
		action, err := result.Review(p, o, expected)
		if err != nil {
			return err
		}
		if action == upload.ReleaseLate {
			if err := s.Schedule(txCtx, candidateID, vs, &o.FileID, "LATE_RESPONSE"); err != nil {
				return err
			}
			stateErr = domain.ErrState
			return nil
		}
		if action == upload.Keep {
			return nil
		}

		var pv int64
		if background {
			p, err = s.deps.Profiles.Lock(txCtx, candidateID)
			if err != nil {
				return err
			}

			pv = p.Version
		} else if action == upload.CancelArchived {
			before := v.Version
			if err := v.Cancel(s.deps.Clock.Now().UTC().Truncate(time.Microsecond)); err != nil {
				return err
			}

			if err := s.deps.Versions.Update(txCtx, v, before); err != nil {
				return err
			}

			if err := s.Schedule(txCtx, candidateID, (*v), &o.FileID, "ARCHIVED"); err != nil {
				return err
			}

			if err := s.deps.Events.Publish(txCtx, "ResumeVersionCancelled", id, v.Version); err != nil {
				return err
			}

			stateErr = domain.ErrState
			return nil
		} else {
			guardExpected := p.Version
			if expected > 0 {
				guardExpected = profileExpected
			}
			pv, err = s.deps.Access.Guard(txCtx, actorID, candidateID, guardExpected)
			if err != nil {
				return err
			}
		}

		v, r, err = s.deps.Access.Version(txCtx, actorID, candidateID, id)
		if err != nil {
			return err
		}

		vs, rs = (*v), (*r)
		if expected > 0 {
			if err := v.ExpectVersion(expected); err != nil {
				return err
			}
		}

		result = upload.Upload{
			Resume:         r,
			Version:        v,
			ProfileVersion: pv,
		}
		before := vs.Version
		resumeBefore := r.Version
		if err := result.ApplyFile(p, o, s.deps.Clock.Now().UTC().Truncate(time.Microsecond)); err != nil {
			return err
		}

		if v.Version == before {
			result.ProfileVersion = p.Version
			return errNoChange
		}

		if v.Version != before {
			if err := s.deps.Versions.Update(txCtx, v, before); err != nil {
				return err
			}
		}
		if r.Version != resumeBefore {
			if err := s.deps.Resumes.Update(txCtx, r, resumeBefore); err != nil {
				return err
			}
			if err := s.deps.Events.Publish(txCtx, "ResumeActiveVersionChanged", rs.ID, r.Version); err != nil {
				return err
			}
		}

		if result.NeedsCleanup() {
			if err := s.Schedule(txCtx, candidateID, (*v), nil, "UPLOAD_FAILED"); err != nil {
				return err
			}
		}

		return s.deps.Events.Publish(txCtx, result.Event(), id, v.Version)
	})
	if errors.Is(err, errNoChange) {
		return result, nil
	}

	if err != nil {
		return upload.Upload{}, apperr.Wrap("resume.applyObservation", err)
	}

	return result, apperr.Wrap("resume.applyObservation", stateErr)
}
