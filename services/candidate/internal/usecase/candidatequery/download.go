package candidatequery

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/access"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/file"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/support"
)

func (s *Service) GetResumeDownloadURL(ctx context.Context, actor, versionID uuid.UUID) (file.Download, error) {
	v, err := s.deps.Versions.Get(ctx, versionID)
	if err != nil {
		return file.Download{}, err
	}
	vs := v.Snapshot()
	r, err := s.deps.Resumes.Get(ctx, vs.ResumeID)
	if err != nil {
		return file.Download{}, err
	}
	rs := r.Snapshot()
	owner, err := s.readableProfile(ctx, actor, rs.CandidateID)
	if err != nil {
		return file.Download{}, err
	}
	if rs.Lifecycle != resume.Active || vs.Status != resumeversion.Ready || vs.FileID == nil {
		return file.Download{}, domain.ErrNotFound
	}
	if !owner {
		ok, err := s.check(ctx, actor, rs.CandidateID, versionID, access.DownloadResume)
		if err != nil {
			return file.Download{}, err
		}
		if !ok {
			return file.Download{}, domain.ErrNotFound
		}
	}
	response, err := s.deps.Files.Download(ctx, file.DownloadRequest{ActorID: actor, CandidateID: rs.CandidateID, ResumeVersionID: versionID, FileID: *vs.FileID, Purpose: file.Purpose, TTL: s.limits.DownloadTTL})
	if err != nil {
		return file.Download{}, errors.Join(domain.ErrDependency, err)
	}
	now := s.deps.Clock.Now()
	if err := support.URL(response.URL, response.ExpiresAt, now); err != nil {
		return file.Download{}, err
	}
	if response.ExpiresAt.After(now.Add(s.limits.DownloadTTL)) {
		return file.Download{}, domain.ErrDependency
	}
	// Recheck local privacy, deletion and permission after the network round trip.
	current, err := s.deps.Resumes.Get(ctx, rs.ID)
	if err != nil || current.Snapshot().Lifecycle != resume.Active {
		return file.Download{}, domain.ErrNotFound
	}
	owner, err = s.readableProfile(ctx, actor, rs.CandidateID)
	if err != nil {
		return file.Download{}, err
	}
	if !owner {
		ok, err := s.check(ctx, actor, rs.CandidateID, versionID, access.DownloadResume)
		if err != nil {
			return file.Download{}, err
		}
		if !ok {
			return file.Download{}, domain.ErrNotFound
		}
	}
	return response, nil
}
