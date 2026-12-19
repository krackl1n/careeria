package openfga

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/authz"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
)

type Client interface {
	Require(context.Context, authz.Access) error
}

type Authorizer struct {
	Client   Client
	TenantID string
}

func (a Authorizer) Authorize(ctx context.Context, actor uuid.UUID, scope access.Scope, action access.Action) error {
	var kind string
	var id uuid.UUID
	switch action {
	case access.CreateTemplate, access.ManageTemplate, access.ViewTemplate, access.ViewRevision, access.AssignAssessment:
		kind, id = "company", scope.CompanyID
	case access.ViewSession:
		if scope.SessionID == uuid.Nil {
			kind, id = "candidate", scope.CandidateID
		} else {
			kind, id = "assessment_session", scope.SessionID
		}
	case access.ExecuteSession, access.ReviewSession, access.EvaluateSession, access.ViewReport, access.JoinLiveCoding:
		kind, id = "assessment_session", scope.SessionID
	}

	if id == uuid.Nil || actor == uuid.Nil {
		return fmt.Errorf("invalid %s scope: %w", action, domain.ErrForbidden)
	}
	check := authz.Access{
		Actor:       authz.Actor{Type: "user", ID: actor.String()},
		Tenant:      authz.Tenant{ID: a.TenantID},
		Resource:    authz.Resource(kind, id.String()),
		Permission:  string(action),
		Consistency: authz.ConsistencyHigherConsistency,
	}
	if (kind == "candidate" || kind == "assessment_session") && scope.VerifiedOwnerID == actor && (action == access.ViewSession || action == access.ExecuteSession) {
		check.ContextualTuples = []authz.Tuple{{Subject: authz.User("user", actor.String()), Relation: "owner", Object: check.Resource}}
	}
	err := a.Client.Require(ctx, check)
	if errors.Is(err, authz.ErrDenied) {
		return fmt.Errorf("authorize %s: %w", action, domain.ErrForbidden)
	}
	if err != nil {
		return fmt.Errorf("check %s: %w", action, err)
	}
	return nil
}
