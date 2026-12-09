package vacancy

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/ctxmeta"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

type authorizerStub struct {
	access Access
	err    error
}

func (s *authorizerStub) Require(_ context.Context, access Access) error {
	s.access = access
	return s.err
}

func TestRequire(t *testing.T) {
	for _, tc := range []struct {
		name      string
		source    error
		principal bool
		want      apperr.Type
	}{
		{
			name:      "allowed",
			principal: true,
		},
		{
			name:      "denied",
			source:    domain.ErrPermissionDenied,
			principal: true,
			want:      apperr.TypeForbidden,
		},
		{
			name:      "unavailable",
			source:    errors.New("offline"),
			principal: true,
			want:      apperr.TypeUnavailable,
		},
		{
			name: "missing principal",
			want: apperr.TypeUnauthorized,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fga := &authorizerStub{err: tc.source}
			s := &AuthorizedService{authorizer: fga}
			company, resource, user := uuid.New(), uuid.New(), uuid.New()
			ctx := context.Background()
			if tc.principal {
				ctx = ctxmeta.WithPrincipal(ctx, ctxmeta.Principal{SubjectID: user.String()})
			}
			err := s.require(ctx, company, "vacancy", resource, "can_publish")
			if tc.want != apperr.TypeUnknown {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v, want %s", err, tc.want)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if fga.access.UserID != user || fga.access.CompanyID != company || fga.access.ResourceID != resource || fga.access.Permission != "can_publish" || fga.access.Resource != "vacancy" {
				t.Fatalf("wrong access: %+v", fga.access)
			}
		})
	}
}
