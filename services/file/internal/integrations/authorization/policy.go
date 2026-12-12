package authorization

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
)

type Rule struct {
	Purposes      []string
	ResourceTypes []string
	Actions       []access.Action
}

type Policy struct{ Services map[string]Rule }

func (p Policy) Validate() error {
	for name, r := range p.Services {
		if name == "" || len(r.Purposes) == 0 || len(r.ResourceTypes) == 0 || len(r.Actions) == 0 {
			return fmt.Errorf("service %q requires purposes, resource types and actions", name)
		}
	}
	return nil
}

type Authorizer struct {
	policy     Policy
	identities map[string]uuid.UUID
}

func New(p Policy, identities map[string]uuid.UUID) (*Authorizer, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if len(identities) == 0 {
		return nil, fmt.Errorf("service identities are required")
	}
	return &Authorizer{policy: p, identities: identities}, nil
}

func (a *Authorizer) Authorize(ctx context.Context, caller access.Caller, resource access.Resource, action access.Action) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := caller.RequireTrusted(); err != nil {
		return err
	}
	r, ok := a.policy.Services[caller.Service]
	if !ok || a.identities[caller.Service] != caller.IdentityID || resource.OwnerService != caller.Service || resource.OwnerIdentityID == uuid.Nil || resource.ResourceID == uuid.Nil || !slices.Contains(r.Purposes, resource.Purpose) || !slices.Contains(r.ResourceTypes, resource.ResourceType) || !slices.Contains(r.Actions, action) {
		return fmt.Errorf("service resource scope: %w", domain.ErrForbidden)
	}
	return nil
}
