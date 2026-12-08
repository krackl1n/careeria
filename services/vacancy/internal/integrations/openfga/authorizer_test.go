package openfga

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/authz"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	authorization "github.com/krackl1n/careeria/services/vacancy/internal/transport/grpc/vacancy"
)

type authorizerStub struct {
	access authz.Access
	err    error
}

func (s *authorizerStub) Check(context.Context, authz.Access) (authz.Decision, error) {
	panic("unexpected Check")
}

func (s *authorizerStub) Require(_ context.Context, access authz.Access) error {
	s.access = access
	return s.err
}

func TestRequire(t *testing.T) {
	failure := errors.New("unavailable")
	for _, tc := range []struct {
		name         string
		source       error
		missingActor bool
		want         error
	}{
		{name: "allowed"},
		{
			name:   "denied",
			source: authz.ErrDenied,
			want:   domain.ErrPermissionDenied,
		},
		{
			name:   "provider failure",
			source: failure,
			want:   failure,
		},
		{
			name:         "missing actor",
			missingActor: true,
			want:         domain.ErrInvalidVacancy,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &authorizerStub{err: tc.source}
			adapter, err := NewAuthorizer(client)
			if err != nil {
				t.Fatal(err)
			}
			access := authorization.Access{
				UserID:     uuid.New(),
				CompanyID:  uuid.New(),
				ResourceID: uuid.New(),
				Resource:   "vacancy",
				Permission: "can_publish",
			}
			if tc.missingActor {
				access.UserID = uuid.Nil
			}
			err = adapter.Require(context.Background(), access)
			if tc.missingActor {
				if err == nil {
					t.Fatal("missing actor accepted")
				}
				return
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
			if tc.want == nil && (client.access.Actor.ID != access.UserID.String() || client.access.Resource.String() != "vacancy:"+access.ResourceID.String() || client.access.Tenant.ID != access.CompanyID.String() || client.access.Permission != access.Permission) {
				t.Fatal("OpenFGA binding lost")
			}
		})
	}
}
