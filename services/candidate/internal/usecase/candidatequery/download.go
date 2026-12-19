package candidatequery

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	file "github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) GetResumeDownloadURL(ctx context.Context, actor, versionID, applicationID uuid.UUID) (file.Download, error) {
	v, err := s.deps.Versions.Get(ctx, versionID)
	if err != nil {
		return file.Download{}, apperr.Wrap("candidatequery.GetResumeDownloadURL", err)
	}

	vs := (*v)
	r, err := s.deps.Resumes.Get(ctx, vs.ResumeID)
	if err != nil {
		return file.Download{}, apperr.Wrap("candidatequery.GetResumeDownloadURL", err)
	}

	rs := (*r)
	if rs.Lifecycle != resume.Active || vs.Status != resumeversion.Ready || vs.FileID == nil {
		return file.Download{}, apperr.Wrap("candidatequery.GetResumeDownloadURL", domain.ErrNotFound)
	}
	authorize := func() error {
		if applicationID != uuid.Nil {
			if s.deps.Submissions == nil {
				return domain.ErrDependency
			}
			return s.deps.Submissions.CheckSubmission(ctx, actor, applicationID, rs.CandidateID, rs.ID, versionID)
		}
		owner, err := s.deps.Access.Readable(ctx, actor, rs.CandidateID)
		if err != nil || owner {
			return err
		}
		ok, err := s.deps.Access.Check(ctx, actor, rs.CandidateID, versionID, profile.DownloadResume)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrNotFound
		}
		return nil
	}
	if err := authorize(); err != nil {
		return file.Download{}, apperr.Wrap("candidatequery.GetResumeDownloadURL", err)
	}
	response, err := s.deps.Files.Download(ctx, actor, rs.CandidateID, versionID, *vs.FileID)
	if err != nil {
		return file.Download{}, errors.Join(domain.ErrDependency, err)
	}

	current, err := s.deps.Resumes.Get(ctx, rs.ID)
	if err != nil || current.Lifecycle != resume.Active {
		return file.Download{}, apperr.Wrap("candidatequery.GetResumeDownloadURL", domain.ErrNotFound)
	}

	if err := authorize(); err != nil {
		return file.Download{}, apperr.Wrap("candidatequery.GetResumeDownloadURL", err)
	}
	return response, nil
}
