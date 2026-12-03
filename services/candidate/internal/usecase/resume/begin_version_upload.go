package resume

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
	"github.com/krackl1n/careeria/services/candidate/internal/requesthash"
)

func (s *Service) BeginResumeVersionUpload(ctx context.Context, in dto.BeginVersionUpload) (dto.UploadResult, error) {
	if in.OperationID == uuid.Nil {
		return dto.UploadResult{}, domain.ErrInvalid
	}

	if _, err := s.ownedResume(ctx, in.Target, in.ResumeID); err != nil {
		return dto.UploadResult{}, err
	}

	hash, err := requesthash.Hash(struct {
		Actor     uuid.UUID
		Candidate uuid.UUID
		Resume    uuid.UUID
		Filename  string
	}{in.ActorID, in.CandidateID, in.ResumeID, in.OriginalFilename})
	if err != nil {
		return dto.UploadResult{}, err
	}

	if v, err := s.deps.Versions.GetByOperation(ctx, in.OperationID); err == nil {
		return s.retryBegin(ctx, in.Target, v, hash)
	} else if !errors.Is(err, domain.ErrNotFound) {
		return dto.UploadResult{}, err
	}

	var v *resumeversion.Version
	err = s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		if _, err := s.guardProfile(txCtx, in.Target); err != nil {
			return err
		}

		r, err := s.ownedResume(txCtx, in.Target, in.ResumeID)
		if err != nil {
			return err
		}

		last, err := s.deps.Resumes.LastOrdinal(txCtx, in.ResumeID)
		if err != nil {
			return err
		}

		ordinal, err := r.BeginVersion(last, s.now())
		if err != nil {
			return err
		}

		if err := s.deps.Resumes.Update(txCtx, r, in.ExpectedVersion); err != nil {
			return err
		}

		v, err = resumeversion.New(s.deps.IDs.New(), in.ResumeID, in.OperationID, ordinal, hash, in.OriginalFilename, s.now())
		if err != nil {
			return err
		}

		if err := s.deps.Versions.Create(txCtx, v); err != nil {
			return err
		}

		return s.recordEvent(txCtx, events.NewResumeVersionStarted, v.ID, 1)
	})
	if errors.Is(err, domain.ErrConflict) {
		if existing, lookup := s.deps.Versions.GetByOperation(ctx, in.OperationID); lookup == nil {
			return s.retryBegin(ctx, in.Target, existing, hash)
		} else if !errors.Is(lookup, domain.ErrNotFound) {
			return dto.UploadResult{}, lookup
		}
	}

	if err != nil {
		return dto.UploadResult{}, err
	}

	return s.beginFile(ctx, in.Target, v)
}
