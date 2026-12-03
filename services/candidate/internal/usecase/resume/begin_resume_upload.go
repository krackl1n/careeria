package resume

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
	"github.com/krackl1n/careeria/services/candidate/internal/requesthash"
)

func (s *Service) BeginResumeUpload(ctx context.Context, in dto.BeginResumeUpload) (dto.UploadResult, error) {
	if in.OperationID == uuid.Nil {
		return dto.UploadResult{}, domain.ErrInvalid
	}

	if _, err := s.ownedProfile(ctx, in.ActorID, in.CandidateID); err != nil {
		return dto.UploadResult{}, err
	}

	hash, err := requesthash.Hash(struct {
		Actor     uuid.UUID
		Candidate uuid.UUID
		Title     string
		Language  string
		Filename  string
	}{in.ActorID, in.CandidateID, in.Title, in.Language, in.OriginalFilename})
	if err != nil {
		return dto.UploadResult{}, err
	}

	if v, err := s.deps.Versions.GetByOperation(ctx, in.OperationID); err == nil {
		return s.retryBegin(ctx, in.Target, v, hash)
	} else if !errors.Is(err, domain.ErrNotFound) {
		return dto.UploadResult{}, err
	}

	now := s.now()
	r, err := resumedom.New(s.deps.IDs.New(), in.CandidateID, in.Title, in.Language, now)
	if err != nil {
		return dto.UploadResult{}, err
	}

	v, err := resumeversion.New(s.deps.IDs.New(), r.ID, in.OperationID, 1, hash, in.OriginalFilename, now)
	if err != nil {
		return dto.UploadResult{}, err
	}

	err = s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		if _, err := s.guardProfile(txCtx, in.Target); err != nil {
			return err
		}

		if err := s.deps.Resumes.Create(txCtx, r, in.OperationID, hash); err != nil {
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
