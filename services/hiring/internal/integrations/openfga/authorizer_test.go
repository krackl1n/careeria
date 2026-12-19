package openfga

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/authz"
	"github.com/krackl1n/careeria/services/hiring/internal/domain/access"
)

type clientStub struct {
	calls  []authz.Access
	failAt int
	err    error
}

func (c *clientStub) Require(_ context.Context, request authz.Access) error {
	c.calls = append(c.calls, request)
	if len(c.calls) == c.failAt {
		return c.err
	}
	return nil
}
func TestCanApplyVacancy(t *testing.T) {
	for _, tc := range []struct {
		name   string
		failAt int
		err    error
		want   error
		calls  int
	}{
		{name: "candidate and vacancy checked", calls: 2},
		{name: "candidate denied", failAt: 1, err: authz.ErrDenied, want: access.ErrDenied, calls: 1},
		{name: "vacancy denied", failAt: 2, err: authz.ErrDenied, want: access.ErrDenied, calls: 2},
		{name: "dependency outage", failAt: 1, err: errors.New("offline"), want: access.ErrUnavailable, calls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &clientStub{failAt: tc.failAt, err: tc.err}
			authorizer, err := New(client, "platform")
			if err != nil {
				t.Fatal(err)
			}
			actor, candidate, vacancy := uuid.New(), uuid.New(), uuid.New()
			err = authorizer.CanApplyVacancy(t.Context(), actor, candidate, vacancy)
			if !errors.Is(err, tc.want) || len(client.calls) != tc.calls {
				t.Fatalf("calls=%d, error=%v", len(client.calls), err)
			}
			first := client.calls[0]
			if first.Actor.ID != actor.String() || first.Resource.String() != "candidate:"+candidate.String() || first.Permission != "apply" || first.Consistency != authz.ConsistencyHigherConsistency {
				t.Fatal("wrong authorization scope")
			}
		})
	}
}

type applicationRole string

func (r applicationRole) ApplicationRole(context.Context, uuid.UUID, uuid.UUID) (string, error) {
	return string(r), nil
}

func TestContextualRolesAreBoundToOneApplication(t *testing.T) {
	for _, role := range []string{"applicant", "vacancy_author", "unexpected"} {
		stub := &clientStub{}
		auth, err := New(stub, "careeria")
		if err != nil {
			t.Fatal(err)
		}
		actor, id := uuid.New(), uuid.New()
		err = auth.WithRelationships(applicationRole(role)).CanViewApplication(t.Context(), actor, id)
		if err != nil {
			t.Fatal(err)
		}
		tuples := stub.calls[0].ContextualTuples
		if role == "unexpected" {
			if len(tuples) != 0 {
				t.Fatal("unrecognized role sent to OpenFGA")
			}
			continue
		}
		if len(tuples) != 1 || tuples[0].Relation != role || tuples[0].Object != authz.Resource("application", id.String()) || tuples[0].Subject != authz.User("user", actor.String()) {
			t.Fatal("invalid contextual scope")
		}
	}
}
