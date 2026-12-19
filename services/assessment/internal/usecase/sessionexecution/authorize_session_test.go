package sessionexecution

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
)

type ownerDirectory uuid.UUID

func (d ownerDirectory) OwnedCandidateID(context.Context, uuid.UUID) (uuid.UUID, error) {
	return uuid.UUID(d), nil
}

type ownerCheck struct{}

func (ownerCheck) Authorize(_ context.Context, actor uuid.UUID, scope access.Scope, _ access.Action) error {
	if scope.VerifiedOwnerID == actor {
		return nil
	}
	return domain.ErrForbidden
}

func TestAuthorizeSessionOwner(t *testing.T) {
	actor, candidate := uuid.New(), uuid.New()
	s := Service{authorizer: ownerCheck{}, candidates: ownerDirectory(candidate)}
	scope := access.Scope{SessionID: uuid.New(), CandidateID: candidate}
	for _, action := range []access.Action{access.ExecuteSession, access.ViewSession} {
		if err := s.authorizeSession(context.Background(), actor, scope, action); err != nil {
			t.Fatal(err)
		}
	}
	for _, action := range []access.Action{access.EvaluateSession, access.ReviewSession, access.AssignAssessment} {
		if !errors.Is(s.authorizeSession(context.Background(), actor, scope, action), domain.ErrForbidden) {
			t.Fatalf("owner received %s", action)
		}
	}
	scope.CandidateID = uuid.New()
	for _, action := range []access.Action{access.ExecuteSession, access.ViewSession} {
		if !errors.Is(s.authorizeSession(context.Background(), actor, scope, action), domain.ErrForbidden) {
			t.Fatalf("outsider received %s", action)
		}
	}
}
