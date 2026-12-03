package resumecleanup

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/file"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
)

func (s *Service) release(ctx context.Context, job resumecleanup.Job) error {
	v, err := s.deps.Versions.Get(ctx, job.ResumeVersionID)
	if err != nil {
		return err
	}
	vs := v.Snapshot()
	if vs.OperationID != job.UploadOperationID {
		return domain.ErrDependency
	}
	r, err := s.deps.Resumes.Get(ctx, vs.ResumeID)
	if err != nil {
		return err
	}
	p, err := s.deps.Profiles.Get(ctx, r.Snapshot().CandidateID)
	if err != nil {
		return err
	}
	o, err := s.deps.Files.Lookup(ctx, job.UploadOperationID)
	if err != nil {
		return errors.Join(domain.ErrDependency, err)
	}
	if !o.Resolved {
		return domain.ErrDependency
	}
	if !o.Exists {
		return nil
	}
	if o.OperationID != vs.OperationID || o.ResumeVersionID != vs.ID || o.CandidateID != p.Snapshot().ID || o.IdentityID != p.Snapshot().IdentityID || o.Purpose != file.Purpose || o.FileID == uuid.Nil {
		return domain.ErrDependency
	}
	if job.FileID != nil && *job.FileID != o.FileID {
		return domain.ErrDependency
	}
	err = s.deps.Files.Release(ctx, file.ReleaseRequest{OperationID: job.OperationID, UploadOperationID: job.UploadOperationID, CandidateID: p.Snapshot().ID, ResumeVersionID: job.ResumeVersionID, FileID: &o.FileID, Purpose: file.Purpose})
	if err != nil {
		return errors.Join(domain.ErrDependency, err)
	}
	return nil
}
