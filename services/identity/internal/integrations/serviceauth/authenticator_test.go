package serviceauth

import (
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestRecipientAuthenticator(t *testing.T) {
	for _, tt := range []struct {
		name       string
		configured string
		header     string
		want       codes.Code
	}{
		{"valid", "secret", "Bearer secret", codes.OK},
		{"disabled", "", "Bearer secret", codes.Unauthenticated},
		{"wrong scheme", "secret", "Basic secret", codes.Unauthenticated},
		{"empty", "secret", "Bearer", codes.Unauthenticated},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := metadata.NewIncomingContext(t.Context(), metadata.Pairs("authorization", tt.header))
			principal, err := (RecipientAuthenticator{Token: tt.configured}).Authenticate(ctx, "method")
			if status.Code(err) != tt.want {
				t.Fatal(err)
			}
			if err == nil && principal.SubjectID != "notification" {
				t.Fatal("wrong service identity")
			}
		})
	}
}

func TestInternalAuthenticator(t *testing.T) {
	for _, tc := range []struct {
		name    string
		method  string
		token   string
		allowed bool
	}{
		{"directory credential", "/careeria.identity.admin.v1.IdentityDirectoryService/RequireActiveIdentities", "directory-secret", true},
		{"recipient token cannot enumerate identities", "/careeria.identity.admin.v1.IdentityDirectoryService/RequireActiveIdentities", "recipient-secret", false},
		{"directory token cannot read email", "/careeria.identity.admin.v1.IdentityRecipientService/GetRecipientEmail", "directory-secret", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			auth := InternalAuthenticator{DirectoryToken: "directory-secret", RecipientToken: "recipient-secret"}
			ctx := metadata.NewIncomingContext(t.Context(), metadata.Pairs("authorization", "Bearer "+tc.token))
			_, err := auth.Authenticate(ctx, tc.method)
			if (err == nil) != tc.allowed {
				t.Fatalf("authentication: %v", err)
			}
		})
	}
}
