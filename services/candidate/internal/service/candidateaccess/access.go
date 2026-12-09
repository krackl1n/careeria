package candidateaccess

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type Profiles interface {
	Get(context.Context, uuid.UUID) (*profile.Profile, error)
	GuardActive(context.Context, uuid.UUID, uuid.UUID, int64, time.Time) (int64, error)
}

type Resumes interface {
	Get(context.Context, uuid.UUID) (*resume.Resume, error)
}

type Versions interface {
	Get(context.Context, uuid.UUID) (*resumeversion.Version, error)
}

type Clock interface{ Now() time.Time }
type Access struct {
	profiles Profiles
	resumes  Resumes
	versions Versions
	clock    Clock
}

func New(profiles Profiles, resumes Resumes, versions Versions, clock Clock) *Access {
	return &Access{
		profiles: profiles,
		resumes:  resumes,
		versions: versions,
		clock:    clock,
	}
}

func (a *Access) Profile(ctx context.Context, actor, id uuid.UUID) (*profile.Profile, error) {
	p, err := a.profiles.Get(ctx, id)
	if err != nil {
		return nil, apperr.Wrap("candidateaccess.Profile", err)
	}
	if err := p.RequireOwner(actor); err != nil {
		return nil, apperr.Wrap("candidateaccess.Profile", err)
	}
	return p, nil
}

func (a *Access) Guard(ctx context.Context, actor, id uuid.UUID, expected int64) (int64, error) {
	p, err := a.profiles.Get(ctx, id)
	if err != nil {
		return 0, apperr.Wrap("candidateaccess.Guard", err)
	}
	now := a.clock.Now().UTC().Truncate(time.Microsecond)
	if err := p.RegisterSectionChange(actor, expected, now); err != nil {
		return 0, apperr.Wrap("candidateaccess.Guard", err)
	}
	return a.profiles.GuardActive(ctx, id, actor, expected, now)
}

func (a *Access) Resume(ctx context.Context, actor, candidate, id uuid.UUID) (*resume.Resume, error) {
	if _, err := a.Profile(ctx, actor, candidate); err != nil {
		return nil, apperr.Wrap("candidateaccess.Resume", err)
	}
	r, err := a.resumes.Get(ctx, id)
	if err != nil {
		return nil, apperr.Wrap("candidateaccess.Resume", err)
	}
	if err := r.RequireCandidate(candidate); err != nil {
		return nil, apperr.Wrap("candidateaccess.Resume", err)
	}
	return r, nil
}

func (a *Access) Version(ctx context.Context, actor, candidate, id uuid.UUID) (*resumeversion.Version, *resume.Resume, error) {
	v, err := a.versions.Get(ctx, id)
	if err != nil {
		return nil, nil, apperr.Wrap("candidateaccess.Version", err)
	}
	r, err := a.Resume(ctx, actor, candidate, v.ResumeID)
	return v, r, apperr.Wrap("candidateaccess.Version", err)
}
