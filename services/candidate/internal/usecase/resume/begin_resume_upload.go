package resume

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/support"
)

func (s *Service) BeginResumeUpload(ctx context.Context, in command.BeginResumeUpload) (command.UploadResult, error) {
	if in.OperationID == uuid.Nil {
		return command.UploadResult{}, domain.ErrInvalid
	}
	if _, err := s.deps.Core.OwnedProfile(ctx, in.ActorID, in.CandidateID); err != nil {
		return command.UploadResult{}, err
	}
	hash, err := support.Hash(struct {
		Actor, Candidate          uuid.UUID
		Title, Language, Filename string
	}{in.ActorID, in.CandidateID, in.Title, in.Language, in.OriginalFilename})
	if err != nil {
		return command.UploadResult{}, err
	}
	if v, err := s.deps.Versions.GetByOperation(ctx, in.OperationID); err == nil {
		return s.retryBegin(ctx, in.Target, v, hash)
	} else if !errors.Is(err, domain.ErrNotFound) {
		return command.UploadResult{}, err
	}
	now := s.deps.Core.Now()
	r, err := resumedom.New(s.deps.Core.IDs.New(), in.CandidateID, in.Title, in.Language, now)
	if err != nil {
		return command.UploadResult{}, err
	}
	v, err := resumeversion.New(s.deps.Core.IDs.New(), r.Snapshot().ID, in.OperationID, 1, hash, in.OriginalFilename, now)
	if err != nil {
		return command.UploadResult{}, err
	}
	err = s.deps.Core.Transactions.Do(ctx, func(tx context.Context) error {
		if _, err := s.deps.Core.Guard(tx, in.Target); err != nil {
			return err
		}
		if err := s.deps.Resumes.Create(tx, r, in.OperationID, hash); err != nil {
			return err
		}
		if err := s.deps.Versions.Create(tx, v); err != nil {
			return err
		}
		return s.deps.Core.Event(tx, "ResumeVersionStarted", "ResumeVersion", v.Snapshot().ID, 1)
	})
	if errors.Is(err, domain.ErrConflict) {
		if existing, lookup := s.deps.Versions.GetByOperation(ctx, in.OperationID); lookup == nil {
			return s.retryBegin(ctx, in.Target, existing, hash)
		} else if !errors.Is(lookup, domain.ErrNotFound) {
			return command.UploadResult{}, lookup
		}
	}
	if err != nil {
		return command.UploadResult{}, err
	}
	return s.beginFile(ctx, in.Target, v)
}
