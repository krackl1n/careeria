package resume

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	upload "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeupload"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) BeginResumeUpload(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	operationID uuid.UUID,
	title string,
	language string,
	originalFilename string,
) (upload.Upload, error) {
	if operationID == uuid.Nil {
		return upload.Upload{}, apperr.Wrap("resume.BeginResumeUpload", domain.ErrInvalid)
	}

	if _, err := s.deps.Access.Profile(ctx, actorID, candidateID); err != nil {
		return upload.Upload{}, apperr.Wrap("resume.BeginResumeUpload", err)
	}

	hash, err := s.deps.Fingerprints.Resume(actorID, candidateID, title, language, originalFilename)
	if err != nil {
		return upload.Upload{}, apperr.Wrap("resume.BeginResumeUpload", err)
	}

	if v, err := s.deps.Versions.GetByOperation(ctx, operationID); err == nil {
		return s.deps.Uploads.Retry(ctx, actorID, candidateID, expectedProfileVersion, v, hash)
	} else if !errors.Is(err, domain.ErrNotFound) {
		return upload.Upload{}, apperr.Wrap("resume.BeginResumeUpload", err)
	}

	now := s.deps.Clock.Now().UTC().Truncate(time.Microsecond)
	r, err := resumedom.New(s.deps.IDs.New(), candidateID, title, language, now)
	if err != nil {
		return upload.Upload{}, apperr.Wrap("resume.BeginResumeUpload", err)
	}

	v, err := resumeversion.New(s.deps.IDs.New(), r.ID, operationID, 1, hash, originalFilename, now)
	if err != nil {
		return upload.Upload{}, apperr.Wrap("resume.BeginResumeUpload", err)
	}

	err = s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		if _, err := s.deps.Access.Guard(txCtx, actorID, candidateID, expectedProfileVersion); err != nil {
			return err
		}

		if err := s.deps.Resumes.Create(txCtx, r, operationID, hash); err != nil {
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
			return upload.Upload{}, apperr.Wrap("resume.BeginResumeUpload", lookup)
		}
	}

	if err != nil {
		return upload.Upload{}, apperr.Wrap("resume.BeginResumeUpload", err)
	}

	return s.deps.Uploads.Begin(ctx, actorID, candidateID, expectedProfileVersion, v)
}
