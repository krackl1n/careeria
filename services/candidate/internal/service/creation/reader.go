package creation

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

type Index interface {
	Get(context.Context, string, uuid.UUID) (uuid.UUID, string, error)
}

type Profiles interface {
	Get(context.Context, uuid.UUID) (*profile.Profile, error)
}

type Experiences interface {
	Get(context.Context, uuid.UUID) (*experience.Experience, error)
}

type Educations interface {
	Get(context.Context, uuid.UUID) (*education.Education, error)
}

type Reader struct {
	index       Index
	profiles    Profiles
	experiences Experiences
	educations  Educations
}

func New(index Index, profiles Profiles, experiences Experiences, educations Educations) *Reader {
	return &Reader{
		index:       index,
		profiles:    profiles,
		experiences: experiences,
		educations:  educations,
	}
}

func (r *Reader) Profile(ctx context.Context, key uuid.UUID) (*profile.Profile, string, error) {
	id, hash, err := r.index.Get(ctx, "profile", key)
	if err != nil {
		return nil, "", apperr.Wrap("creation.Profile", err)
	}
	entity, err := r.profiles.Get(ctx, id)
	return entity, hash, apperr.Wrap("creation.Profile", err)
}

func (r *Reader) Experience(ctx context.Context, key uuid.UUID) (*experience.Experience, string, error) {
	id, hash, err := r.index.Get(ctx, "experience", key)
	if err != nil {
		return nil, "", apperr.Wrap("creation.Experience", err)
	}
	entity, err := r.experiences.Get(ctx, id)
	return entity, hash, apperr.Wrap("creation.Experience", err)
}

func (r *Reader) Education(ctx context.Context, key uuid.UUID) (*education.Education, string, error) {
	id, hash, err := r.index.Get(ctx, "education", key)
	if err != nil {
		return nil, "", apperr.Wrap("creation.Education", err)
	}
	entity, err := r.educations.Get(ctx, id)
	return entity, hash, apperr.Wrap("creation.Education", err)
}
