package openfga

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/authz"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
)

type Policy struct {
	TenantID    string
	PlatformID  string
	Permissions map[access.Action]string
}

func (p Policy) Validate() error {
	for _, action := range []access.Action{access.CreateDirect, access.CreateContext, access.ReadConversation, access.ListConversations, access.AddParticipant, access.RemoveParticipant, access.ArchiveConversation, access.CloseConversation, access.SendMessage, access.EditMessage, access.DeleteMessage, access.MarkRead, access.React, access.DownloadAttachment} {
		check := authz.Access{Actor: authz.Actor{Type: "user", ID: "validation"}, Tenant: authz.Tenant{ID: p.TenantID}, Resource: authz.Resource("platform", p.PlatformID), Permission: p.Permissions[action]}
		if err := check.Validate(); err != nil {
			return fmt.Errorf("communication permission %s: %w", action, err)
		}
	}
	return nil
}

type Client interface {
	Require(context.Context, authz.Access) error
}
type Authorizer struct {
	client Client
	policy Policy
}

func NewAuthorizer(client Client, p Policy) (*Authorizer, error) {
	if client == nil {
		return nil, fmt.Errorf("OpenFGA client is required")
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return &Authorizer{client: client, policy: p}, nil
}
func (a *Authorizer) Authorize(ctx context.Context, actor uuid.UUID, _ access.Resource, action access.Action) error {
	if err := access.RequireIdentity(actor); err != nil {
		return err
	}
	permission, ok := a.policy.Permissions[action]
	if !ok {
		return fmt.Errorf("%w: unsupported communication action", domain.ErrForbidden)
	}
	check := authz.Access{Actor: authz.Actor{Type: "user", ID: actor.String()}, Tenant: authz.Tenant{ID: a.policy.TenantID}, Resource: authz.Resource("platform", a.policy.PlatformID), Permission: permission, Consistency: authz.ConsistencyHigherConsistency}
	switch action {
	case access.ListConversations, access.CreateDirect, access.ReadConversation, access.SendMessage, access.MarkRead:
		check.ContextualTuples = []authz.Tuple{{Subject: authz.User("user", actor.String()), Relation: "authenticated", Object: check.Resource}}
	}
	err := a.client.Require(ctx, check)
	if errors.Is(err, authz.ErrDenied) {
		return fmt.Errorf("authorize %s: %w", action, domain.ErrForbidden)
	}
	if err != nil {
		return fmt.Errorf("authorize %s: %w", action, err)
	}
	return nil
}
