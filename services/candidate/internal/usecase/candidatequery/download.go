package candidatequery

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	file "github.com/krackl1n/careeria/services/candidate/internal/file"
)

func (s *Service) GetResumeDownloadURL(ctx context.Context, actor, versionID uuid.UUID) (file.Download, error) {
	v, err := s.deps.Versions.Get(ctx, versionID)
	if err != nil {
		return file.Download{}, err
	}

	vs := (*v)
	r, err := s.deps.Resumes.Get(ctx, vs.ResumeID)
	if err != nil {
		return file.Download{}, err
	}

	rs := (*r)
	owner, err := s.readableProfile(ctx, actor, rs.CandidateID)
	if err != nil {
		return file.Download{}, err
	}

	if rs.Lifecycle != resume.Active || vs.Status != resumeversion.Ready || vs.FileID == nil {
		return file.Download{}, domain.ErrNotFound
	}

	if !owner {
		ok, err := s.check(ctx, actor, rs.CandidateID, versionID, DownloadResume)
		if err != nil {
			return file.Download{}, err
		}

		if !ok {
			return file.Download{}, domain.ErrNotFound
		}
	}

	response, err := s.deps.Files.Download(ctx, file.DownloadRequest{
		ActorID:         actor,
		CandidateID:     rs.CandidateID,
		ResumeVersionID: versionID,
		FileID:          *vs.FileID,
		Purpose:         file.Purpose,
		TTL:             s.limits.DownloadTTL,
	})
	if err != nil {
		return file.Download{}, errors.Join(domain.ErrDependency, err)
	}

	now := s.deps.Clock.Now()
	if err := file.URL(response.URL, response.ExpiresAt, now); err != nil {
		return file.Download{}, err
	}

	if response.ExpiresAt.After(now.Add(s.limits.DownloadTTL)) {
		return file.Download{}, domain.ErrDependency
	}

	current, err := s.deps.Resumes.Get(ctx, rs.ID)
	if err != nil || current.Lifecycle != resume.Active {
		return file.Download{}, domain.ErrNotFound
	}

	owner, err = s.readableProfile(ctx, actor, rs.CandidateID)
	if err != nil {
		return file.Download{}, err
	}

	if !owner {
		ok, err := s.check(ctx, actor, rs.CandidateID, versionID, DownloadResume)
		if err != nil {
			return file.Download{}, err
		}

		if !ok {
			return file.Download{}, domain.ErrNotFound
		}
	}

	return response, nil
}
