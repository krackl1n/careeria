package principal

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/krackl1n/careeria/ctxmeta"
)

func TestNewResolver(t *testing.T) {
	id := uuid.New()
	for _, tc := range []struct {
		name       string
		identities map[string]uuid.UUID
		invalid    bool
	}{
		{"configured", map[string]uuid.UUID{"candidate": id}, false},
		{"missing", nil, true}, {"blank name", map[string]uuid.UUID{"": id}, true},
		{"noncanonical name", map[string]uuid.UUID{"candidate service": id}, true},
		{"nil identity", map[string]uuid.UUID{"candidate": uuid.Nil}, true},
		{"ambiguous identity", map[string]uuid.UUID{"candidate": id, "hiring": id}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := NewResolver(tc.identities)
			if (err != nil) != tc.invalid {
				t.Fatalf("error = %v", err)
			}
			if err != nil {
				return
			}
			tc.identities["hiring"] = id
			delete(tc.identities, "candidate")
			caller, err := r.Caller(ctxmeta.WithPrincipal(t.Context(), ctxmeta.Principal{SubjectID: id.String()}))
			if err != nil || caller.Service != "candidate" {
				t.Fatalf("resolver configuration changed: %#v, %v", caller, err)
			}
		})
	}
}

func TestCaller(t *testing.T) {
	id := uuid.New()
	for _, tc := range []struct {
		name         string
		subject      string
		metadataOnly bool
		want         codes.Code
	}{
		{"authenticated service", id.String(), false, codes.OK},
		{"missing principal", "", false, codes.Unauthenticated},
		{"metadata alone is not context principal", id.String(), true, codes.Unauthenticated},
		{"invalid UUID", "invalid", false, codes.Unauthenticated},
		{"zero UUID", uuid.Nil.String(), false, codes.Unauthenticated},
		{"unknown service", uuid.NewString(), false, codes.PermissionDenied},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := NewResolver(map[string]uuid.UUID{"candidate": id})
			if err != nil {
				t.Fatal(err)
			}
			ctx := context.Context(t.Context())
			if tc.metadataOnly {
				ctx = metadata.NewIncomingContext(ctx, metadata.Pairs("x-principal-sub", tc.subject, "x-caller-service", "candidate"))
			} else if tc.subject != "" {
				ctx = ctxmeta.WithPrincipal(ctx, ctxmeta.Principal{SubjectID: tc.subject})
			}
			caller, err := r.Caller(ctx)
			if status.Code(err) != tc.want {
				t.Fatalf("error = %v", err)
			}
			if tc.want == codes.OK && (caller.IdentityID != id || caller.Service != "candidate") {
				t.Fatal(caller)
			}
		})
	}
}
