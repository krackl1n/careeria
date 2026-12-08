package grpc

import (
	"errors"
	"fmt"
	"testing"

	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"google.golang.org/grpc/codes"
)

func TestErrorResolverResolve(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code codes.Code
	}{
		{
			"unauthenticated",
			domain.ErrUnauthenticated,
			codes.Unauthenticated,
		},
		{
			"forbidden",
			domain.ErrPermissionDenied,
			codes.PermissionDenied,
		},
		{
			"unavailable",
			fmt.Errorf("%w: %w", domain.ErrAuthorizationUnavailable, errors.New("internal OpenFGA error")),
			codes.Unavailable,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, ok := (ErrorResolver{}).Resolve(test.err)
			if !ok || result.Code != test.code {
				t.Fatalf("resolve %v: %+v, %t", test.err, result, ok)
			}

			if test.code == codes.Unavailable && result.Message != "authorization service unavailable" {
				t.Fatalf("authorization error leaked: %s", result.Message)
			}
		})
	}
}
