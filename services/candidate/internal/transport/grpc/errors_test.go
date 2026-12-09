package grpc

import (
	"fmt"
	"testing"

	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
)

func TestErrorResolverResolve(t *testing.T) {
	for _, tt := range []struct {
		name   string
		source error
		code   codes.Code
		reason string
	}{
		{
			"invalid",
			domain.ErrInvalid,
			codes.InvalidArgument,
			"candidate_invalid_input",
		},
		{
			"state",
			domain.ErrState,
			codes.FailedPrecondition,
			"candidate_invalid_state",
		},
		{
			"version",
			domain.ErrConflict,
			codes.Aborted,
			"candidate_version_conflict",
		},
		{
			"duplicate",
			domain.ErrAlreadyExists,
			codes.AlreadyExists,
			"candidate_already_exists",
		},
		{
			"idempotency",
			domain.ErrIdempotencyConflict,
			codes.AlreadyExists,
			"candidate_operation_reused",
		},
		{
			"dependency",
			domain.ErrDependency,
			codes.Unavailable,
			"candidate_dependency_unavailable",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := fmt.Errorf("handler call: %w", fmt.Errorf("service operation: %w", tt.source))
			result, ok := (ErrorResolver{}).Resolve(source)
			if !ok || result.Code != tt.code || len(result.Details) != 1 {
				t.Fatalf("unexpected classification: %+v", result)
			}
			value, _ := apperr.As(tt.source)
			info, ok := result.Details[0].(*errdetails.ErrorInfo)
			if !ok || info.Reason != tt.reason || info.Domain != "careeria.candidate" || result.Message != value.Message() {
				t.Fatalf("public error metadata was lost: %+v", result)
			}
		})
	}
}
