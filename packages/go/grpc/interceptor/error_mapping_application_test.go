package interceptor

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type upstreamApplicationError struct {
	cause    error
	category string
}

func (e upstreamApplicationError) Error() string    { return "application: " + e.cause.Error() }
func (e upstreamApplicationError) Unwrap() error    { return e.cause }
func (e upstreamApplicationError) Category() string { return e.category }
func (e upstreamApplicationError) Code() string     { return "dependency_failure" }
func (e upstreamApplicationError) Message() string  { return "dependency is unavailable" }
func TestResolveErrorApplicationCause(t *testing.T) {
	for _, test := range []struct {
		name, category     string
		upstream, expected codes.Code
	}{
		{name: "custom provider status", category: "unavailable", upstream: codes.Code(2000), expected: codes.Unavailable},
		{name: "provider not found", category: "unavailable", upstream: codes.NotFound, expected: codes.Unavailable},
		{name: "denial", category: "forbidden", upstream: codes.PermissionDenied, expected: codes.PermissionDenied},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := fmt.Errorf("operation: %w", upstreamApplicationError{category: test.category, cause: status.Error(test.upstream, "private provider error")})
			resolved := resolveError(t.Context(), loggerOrDefault(nil), "/test/Method", ApplicationErrorResolver{Domain: "test"}, source)
			require.Equal(t, test.expected, status.Code(resolved))
			require.NotContains(t, status.Convert(resolved).Message(), "private provider error")
			require.Len(t, status.Convert(resolved).Details(), 1)
		})
	}
}
