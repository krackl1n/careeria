package candidatevisibility

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

type Profiles interface {
	Get(context.Context, uuid.UUID) (*profile.Profile, error)
}

type Authorizer interface {
	Check(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, profile.Permission) (bool, error)
}

type Visibility struct {
	Profiles   Profiles
	Authorizer Authorizer
}

func (v Visibility) Check(ctx context.Context, actor, candidate, version uuid.UUID, permission profile.Permission) (bool, error) {
	if actor == uuid.Nil {
		return false, fmt.Errorf("authorize candidate: %w: actor is missing", domain.ErrUnauthenticated)
	}
	allowed, err := v.Authorizer.Check(ctx, actor, candidate, version, permission)
	if err != nil {
		return false, fmt.Errorf("authorize candidate: %w", errors.Join(domain.ErrDependency, err))
	}
	return allowed, nil
}

func (v Visibility) Readable(ctx context.Context, actor, candidate uuid.UUID) (bool, error) {
	p, err := v.Profiles.Get(ctx, candidate)
	if err != nil {
		return false, fmt.Errorf("read profile visibility: %w", err)
	}
	owner, err := p.ReadableBy(actor)
	if err != nil {
		return false, fmt.Errorf("read profile visibility: %w", err)
	}
	if owner {
		return true, nil
	}
	allowed, err := v.Check(ctx, actor, candidate, uuid.Nil, profile.ViewProfile)
	if err != nil {
		return false, apperr.Wrap("candidatevisibility.Readable", err)
	}
	if !allowed {
		return false, fmt.Errorf("read profile visibility: %w", domain.ErrNotFound)
	}
	return false, nil
}
