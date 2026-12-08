package authentication

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestForwardedPrincipalAuthenticate(t *testing.T) {
	for _, tt := range []struct {
		name     string
		values   []string
		optional bool
		code     codes.Code
		subject  string
	}{
		{name: "missing", code: codes.Unauthenticated},
		{name: "anonymous", optional: true, code: codes.OK},
		{name: "valid", values: []string{"user"}, subject: "user", code: codes.OK},
		{name: "duplicate", values: []string{"user", "other"}, optional: true, code: codes.Unauthenticated},
		{name: "empty", values: []string{"  "}, code: codes.Unauthenticated},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := metadata.NewIncomingContext(context.Background(), metadata.MD{"x-principal-sub": tt.values})
			result, err := (ForwardedPrincipal{Optional: tt.optional}).Authenticate(ctx, "/service/method")
			if status.Code(err) != tt.code || result.SubjectID != tt.subject {
				t.Fatalf("unexpected principal: %+v, %v", result, err)
			}
		})
	}
}
