package openfga

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/authz"
	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
)

type Client interface {
	Require(context.Context, authz.Access) error
}

type Members interface {
	GetByIdentity(context.Context, uuid.UUID, uuid.UUID) (*member.Member, error)
}

type Authorizer struct {
	client  Client
	members Members
	policy  Policy
	rules   map[access.Action]Rule
}

func NewAuthorizer(client Client, members Members, policy Policy) (*Authorizer, error) {
	if client == nil || members == nil {
		return nil, fmt.Errorf("OpenFGA client and company memberships are required")
	}

	if err := policy.Validate(); err != nil {
		return nil, fmt.Errorf("validate company access policy: %w", err)
	}

	return &Authorizer{client: client, members: members, policy: policy, rules: map[access.Action]Rule{
		access.CreateCompany:      policy.CreateCompany,
		access.ReadCompany:        policy.ReadCompany,
		access.UpdateCompany:      policy.UpdateCompany,
		access.SubmitVerification: policy.SubmitVerification,
		access.DecideVerification: policy.DecideVerification,
		access.ReadVerification:   policy.ReadVerification,
		access.BlockCompany:       policy.BlockCompany,
		access.UnblockCompany:     policy.UnblockCompany,
		access.InviteMember:       policy.InviteMember,
		access.ReadInvitation:     policy.ReadInvitation,
		access.RevokeInvitation:   policy.RevokeInvitation,
		access.ChangeRole:         policy.ChangeRole,
		access.GrantOwnership:     policy.GrantOwnership,
		access.SuspendMember:      policy.SuspendMember,
		access.RestoreMember:      policy.RestoreMember,
		access.RemoveMember:       policy.RemoveMember,
		access.ReadMembers:        policy.ReadMembers,
		access.ReadInvitations:    policy.ReadInvitations,
		access.ExpireInvitations:  policy.ExpireInvitations,
	}}, nil
}

func (a *Authorizer) Authorize(ctx context.Context, actorID, companyID uuid.UUID, action access.Action) (access.Grant, error) {
	if actorID == uuid.Nil {
		return access.Grant{}, fmt.Errorf("%w: actor identity is required", domain.ErrForbidden)
	}
	rule, ok := a.rules[action]
	if !ok {
		return access.Grant{}, fmt.Errorf("%w: unknown company action", domain.ErrForbidden)
	}

	if rule.PlatformPermission != "" {
		err := a.client.Require(
			ctx,
			authz.Access{
				Actor:       authz.Actor{Type: "user", ID: actorID.String()},
				Tenant:      authz.Tenant{ID: a.policy.PlatformTenantID},
				Resource:    authz.Resource("platform", a.policy.PlatformID),
				Permission:  rule.PlatformPermission,
				Consistency: authz.ConsistencyHigherConsistency,
			},
		)
		if err == nil {
			return access.Grant{Scope: access.Platform}, nil
		}
		if !errors.Is(err, authz.ErrDenied) {
			return access.Grant{}, fmt.Errorf("check platform permission: %w", err)
		}
	}

	if rule.Permission == "" || companyID == uuid.Nil {
		return access.Grant{}, fmt.Errorf("%w: company action denied", domain.ErrForbidden)
	}
	actor, err := a.members.GetByIdentity(ctx, companyID, actorID)
	if errors.Is(err, domain.ErrNotFound) {
		return access.Grant{}, fmt.Errorf("%w: local membership is required", domain.ErrForbidden)
	}

	if err != nil {
		return access.Grant{}, fmt.Errorf("read current company role: %w", err)
	}

	if actor == nil || !slices.Contains(rule.Roles, string(actor.Role)) {
		return access.Grant{}, fmt.Errorf("%w: local role cannot perform this action", domain.ErrForbidden)
	}

	if err := actor.RequireActiveRole(actor.Role); err != nil {
		return access.Grant{}, err
	}
	err = a.client.Require(
		ctx,
		authz.Access{
			Actor:            authz.Actor{Type: "user", ID: actorID.String()},
			Tenant:           authz.Tenant{ID: companyID.String()},
			ContextualTuples: []authz.Tuple{{Subject: authz.User("user", actorID.String()), Relation: strings.ToLower(string(actor.Role)), Object: authz.Resource("company", companyID.String())}},
			Resource:         authz.Resource("company", companyID.String()),
			Permission:       rule.Permission,
			Consistency:      authz.ConsistencyHigherConsistency,
		},
	)
	if errors.Is(err, authz.ErrDenied) {
		return access.Grant{}, fmt.Errorf("%w: company permission denied", domain.ErrForbidden)
	}

	if err != nil {
		return access.Grant{}, fmt.Errorf("check company permission: %w", err)
	}

	return access.Grant{Scope: access.Membership, Role: actor.Role}, nil
}
