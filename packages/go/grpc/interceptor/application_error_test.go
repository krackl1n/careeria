package interceptor

import (
	"fmt"
	"testing"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
)

type categorizedTestError struct{ category string }

func (e categorizedTestError) Error() string    { return "private error" }
func (e categorizedTestError) Category() string { return e.category }
func (e categorizedTestError) Code() string     { return "business_rule_failed" }
func (e categorizedTestError) Message() string  { return "public message" }

func TestApplicationErrorResolverResolve(t *testing.T) {
	for _, tc := range []struct {
		name     string
		category string
		want     codes.Code
	}{
		{name: "failed precondition", category: "failed_precondition", want: codes.FailedPrecondition},
		{name: "legacy conflict", category: "conflict", want: codes.FailedPrecondition},
		{name: "aborted", category: "aborted", want: codes.Aborted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resolved, ok := (ApplicationErrorResolver{Domain: "test"}).Resolve(fmt.Errorf("operation: %w", categorizedTestError{category: tc.category}))
			if !ok || resolved.Code != tc.want || resolved.Message != "public message" || len(resolved.Details) != 1 {
				t.Fatalf("unexpected resolution %+v", resolved)
			}
			info, ok := resolved.Details[0].(*errdetails.ErrorInfo)
			if !ok || info.Reason != "business_rule_failed" || info.Domain != "test" {
				t.Fatal("error details lost")
			}
		})
	}
}
