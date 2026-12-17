package openfga

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/authz"
	"github.com/krackl1n/careeria/services/hiring/internal/domain/access"
)

type Client interface {
	Require(context.Context, authz.Access) error
}
type Authorizer struct {
	client Client
	tenant string
}

func New(client Client, tenant string) (*Authorizer, error) {
	if client == nil || tenant == "" {
		return nil, fmt.Errorf("Hiring OpenFGA client and tenant are required")
	}
	return &Authorizer{client: client, tenant: tenant}, nil
}
func (a *Authorizer) Require(ctx context.Context, actor, id uuid.UUID, kind, permission string) error {
	if actor == uuid.Nil || id == uuid.Nil {
		return access.ErrDenied
	}
	err := a.client.Require(ctx, authz.Access{Actor: authz.Actor{Type: "user", ID: actor.String()}, Tenant: authz.Tenant{ID: a.tenant}, Resource: authz.Resource(kind, id.String()), Permission: permission, Consistency: authz.ConsistencyHigherConsistency})
	if errors.Is(err, authz.ErrDenied) {
		return fmt.Errorf("%s: %w", permission, access.ErrDenied)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", permission, errors.Join(access.ErrUnavailable, err))
	}
	return nil
}
func (a *Authorizer) CanApplyVacancy(ctx context.Context, actor, candidate, vacancy uuid.UUID) error {
	if err := a.Require(ctx, actor, candidate, "candidate", "apply"); err != nil {
		return err
	}
	return a.Require(ctx, actor, vacancy, "vacancy", "apply")
}
func (a *Authorizer) CanManageApplication(ctx context.Context, actor, id uuid.UUID) error {
	return a.Require(ctx, actor, id, "application", "manage_application")
}
func (a *Authorizer) CanWithdrawApplication(ctx context.Context, actor, id uuid.UUID) error {
	return a.Require(ctx, actor, id, "application", "withdraw_application")
}
func (a *Authorizer) CanViewApplication(ctx context.Context, actor, id uuid.UUID) error {
	return a.Require(ctx, actor, id, "application", "view_application")
}
func (a *Authorizer) CanManageInterview(ctx context.Context, actor, id uuid.UUID) error {
	return a.Require(ctx, actor, id, "application", "manage_interview")
}
func (a *Authorizer) CanSubmitFeedback(ctx context.Context, actor, id uuid.UUID) error {
	return a.Require(ctx, actor, id, "interview", "submit_feedback")
}
func (a *Authorizer) CanAccessInterview(ctx context.Context, actor, id uuid.UUID) error {
	return a.Require(ctx, actor, id, "interview", "access_interview")
}
func (a *Authorizer) CanManageOffer(ctx context.Context, actor, id uuid.UUID) error {
	return a.Require(ctx, actor, id, "application", "manage_offer")
}
func (a *Authorizer) CanViewOffer(ctx context.Context, actor, id uuid.UUID) error {
	return a.Require(ctx, actor, id, "application", "view_offer")
}
func (a *Authorizer) CanRespondToOffer(ctx context.Context, actor, id uuid.UUID) error {
	return a.Require(ctx, actor, id, "application", "respond_offer")
}
