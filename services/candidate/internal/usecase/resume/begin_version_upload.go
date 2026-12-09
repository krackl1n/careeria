package resume

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	upload "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeupload"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) BeginResumeVersionUpload(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	resumeID uuid.UUID,
	operationID uuid.UUID,
	expectedVersion int64,
	originalFilename string,
) (upload.Upload, error) {
	if operationID == uuid.Nil {
		return upload.Upload{}, apperr.Wrap("resume.BeginResumeVersionUpload", domain.ErrInvalid)
	}

	if _, err := s.deps.Access.Resume(ctx, actorID, candidateID, resumeID); err != nil {
		return upload.Upload{}, apperr.Wrap("resume.BeginResumeVersionUpload", err)
	}

	hash, err := s.deps.Fingerprints.ResumeVersion(actorID, candidateID, resumeID, originalFilename)
	if err != nil {
		return upload.Upload{}, apperr.Wrap("resume.BeginResumeVersionUpload", err)
	}

	if v, err := s.deps.Versions.GetByOperation(ctx, operationID); err == nil {
		return s.deps.Uploads.Retry(ctx, actorID, candidateID, expectedProfileVersion, v, hash)
	} else if !errors.Is(err, domain.ErrNotFound) {
		return upload.Upload{}, apperr.Wrap("resume.BeginResumeVersionUpload", err)
	}

	var v *resumeversion.Version
	err = s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		if _, err := s.deps.Access.Guard(txCtx, actorID, candidateID, expectedProfileVersion); err != nil {
			return err
		}

		r, err := s.deps.Access.Resume(txCtx, actorID, candidateID, resumeID)
		if err != nil {
			return err
		}

		last, err := s.deps.Resumes.LastOrdinal(txCtx, resumeID)
		if err != nil {
			return err
		}

		ordinal, err := r.BeginVersion(last, s.deps.Clock.Now().UTC().Truncate(time.Microsecond))
		if err != nil {
			return err
		}

		if err := s.deps.Resumes.Update(txCtx, r, expectedVersion); err != nil {
			return err
		}

		v, err = resumeversion.New(s.deps.IDs.New(), resumeID, operationID, ordinal, hash, originalFilename, s.deps.Clock.Now().UTC().Truncate(time.Microsecond))
		if err != nil {
			return err
		}

		if err := s.deps.Versions.Create(txCtx, v); err != nil {
			return err
		}

		return s.deps.Events.Publish(txCtx, "ResumeVersionStarted", v.ID, 1)
	})
	if errors.Is(err, domain.ErrConflict) || errors.Is(err, domain.ErrAlreadyExists) {
		if existing, lookup := s.deps.Versions.GetByOperation(ctx, operationID); lookup == nil {
			return s.deps.Uploads.Retry(ctx, actorID, candidateID, expectedProfileVersion, existing, hash)
		} else if !errors.Is(lookup, domain.ErrNotFound) {
			return upload.Upload{}, apperr.Wrap("resume.BeginResumeVersionUpload", lookup)
		}
	}

	if err != nil {
		return upload.Upload{}, apperr.Wrap("resume.BeginResumeVersionUpload", err)
	}

	return s.deps.Uploads.Begin(ctx, actorID, candidateID, expectedProfileVersion, v)
}
