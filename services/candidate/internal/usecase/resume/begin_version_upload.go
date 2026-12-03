package resume

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/support"
)

func (s *Service) BeginResumeVersionUpload(ctx context.Context, in command.BeginVersionUpload) (command.UploadResult, error) {
	if in.OperationID == uuid.Nil {
		return command.UploadResult{}, domain.ErrInvalid
	}
	if _, err := s.ownedResume(ctx, in.Target, in.ResumeID); err != nil {
		return command.UploadResult{}, err
	}
	hash, err := support.Hash(struct {
		Actor, Candidate, Resume uuid.UUID
		Filename                 string
	}{in.ActorID, in.CandidateID, in.ResumeID, in.OriginalFilename})
	if err != nil {
		return command.UploadResult{}, err
	}
	if v, err := s.deps.Versions.GetByOperation(ctx, in.OperationID); err == nil {
		return s.retryBegin(ctx, in.Target, v, hash)
	} else if !errors.Is(err, domain.ErrNotFound) {
		return command.UploadResult{}, err
	}
	var v *resumeversion.Version
	err = s.deps.Core.Transactions.Do(ctx, func(tx context.Context) error {
		if _, err := s.deps.Core.Guard(tx, in.Target); err != nil {
			return err
		}
		r, err := s.ownedResume(tx, in.Target, in.ResumeID)
		if err != nil {
			return err
		}
		last, err := s.deps.Resumes.LastOrdinal(tx, in.ResumeID)
		if err != nil {
			return err
		}
		ordinal, err := r.BeginVersion(in.ExpectedVersion, last, s.deps.Core.Now())
		if err != nil {
			return err
		}
		if err := s.deps.Resumes.Update(tx, r, in.ExpectedVersion); err != nil {
			return err
		}
		v, err = resumeversion.New(s.deps.Core.IDs.New(), in.ResumeID, in.OperationID, ordinal, hash, in.OriginalFilename, s.deps.Core.Now())
		if err != nil {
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
