package openfga

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/authz"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	authorization "github.com/krackl1n/careeria/services/vacancy/internal/transport/grpc/vacancy"
)

type Client interface {
	Require(context.Context, authz.Access) error
}

type Membership interface {
	ActiveRole(context.Context, uuid.UUID, uuid.UUID) (string, error)
}
type Authorizer struct {
	members Membership
	client  Client
}

func NewAuthorizer(client Client) (*Authorizer, error) {
	if client == nil {
		return nil, errors.New("openfga client is required")
	}

	return &Authorizer{client: client}, nil
}

func (a *Authorizer) WithMembership(m Membership) *Authorizer {
	return &Authorizer{client: a.client, members: m}
}

func (a *Authorizer) Require(ctx context.Context, access authorization.Access) error {
	if access.UserID == uuid.Nil || access.CompanyID == uuid.Nil || access.ResourceID == uuid.Nil {
		return errors.New("authorization user, company and resource IDs are required")
	}

	check := authz.Access{
		Actor: authz.Actor{
			Type: "user",
			ID:   access.UserID.String(),
		},
		Tenant:     authz.Tenant{ID: access.CompanyID.String()},
		Resource:   authz.Resource(access.Resource, access.ResourceID.String()),
		Permission: access.Permission,
	}
	if a.members != nil {
		role, err := a.members.ActiveRole(ctx, access.UserID, access.CompanyID)
		if err != nil {
			return err
		}
		if role == "owner" || role == "recruiter" {
			check.ContextualTuples = []authz.Tuple{{Subject: authz.User("user", access.UserID.String()), Relation: role, Object: check.Resource}}
		}
		check.Consistency = authz.ConsistencyHigherConsistency
	}
	err := a.client.Require(ctx, check)
	if errors.Is(err, authz.ErrDenied) {
		return domain.ErrPermissionDenied
	}

	if err != nil {
		return fmt.Errorf("check OpenFGA permission: %w", err)
	}

	return nil
}
