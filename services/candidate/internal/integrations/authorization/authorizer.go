package authorization

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/authz"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

type Client interface {
	Check(context.Context, authz.Access) (authz.Decision, error)
}
type Authorizer struct{ Client Client }

func (a Authorizer) Check(ctx context.Context, actor, candidate, version uuid.UUID, permission profile.Permission) (bool, error) {
	if a.Client == nil {
		return false, fmt.Errorf("candidate authorizer client is required")
	}
	kind, id := "candidate", candidate.String()
	if permission == profile.Search {
		kind, id = "platform", "careeria"
	}
	if permission == profile.DownloadResume {
		if version == uuid.Nil {
			return false, nil
		}
		kind, id = "resume_version", version.String()
	}
	result, err := a.Client.Check(ctx, authz.Access{Actor: authz.Actor{Type: "user", ID: actor.String()}, Tenant: authz.Tenant{ID: "platform"}, Resource: authz.Resource(kind, id), Permission: string(permission), Consistency: authz.ConsistencyHigherConsistency})
	if err != nil {
		return false, fmt.Errorf("candidate authorization: %w", err)
	}
	return result.Allowed, nil
}
