package serviceauth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/krackl1n/careeria/ctxmeta"
)

type RecipientAuthenticator struct{ Token string }

func (a RecipientAuthenticator) Authenticate(ctx context.Context, _ string) (ctxmeta.Principal, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get("authorization")
	if a.Token == "" || len(values) != 1 {
		return ctxmeta.Principal{}, status.Error(codes.Unauthenticated, "recipient service credentials are required")
	}
	parts := strings.Fields(values[0])
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ctxmeta.Principal{}, status.Error(codes.Unauthenticated, "invalid recipient service credentials")
	}
	actual := sha256.Sum256([]byte(parts[1]))
	expected := sha256.Sum256([]byte(a.Token))
	if subtle.ConstantTimeCompare(actual[:], expected[:]) != 1 {
		return ctxmeta.Principal{}, status.Error(codes.Unauthenticated, "invalid recipient service credentials")
	}
	return ctxmeta.Principal{SubjectID: "notification"}, nil
}

type DirectoryAuthenticator struct{ Token string }

func (a DirectoryAuthenticator) Authenticate(ctx context.Context, method string) (ctxmeta.Principal, error) {
	principal, err := (RecipientAuthenticator{Token: a.Token}).Authenticate(ctx, method)
	if err != nil {
		return ctxmeta.Principal{}, err
	}
	principal.SubjectID = "communication"
	return principal, nil
}

type InternalAuthenticator struct {
	RecipientToken string
	DirectoryToken string
}

func (a InternalAuthenticator) Authenticate(ctx context.Context, method string) (ctxmeta.Principal, error) {
	if method == "/careeria.identity.admin.v1.IdentityDirectoryService/RequireActiveIdentities" {
		return (DirectoryAuthenticator{Token: a.DirectoryToken}).Authenticate(ctx, method)
	}
	return (RecipientAuthenticator{Token: a.RecipientToken}).Authenticate(ctx, method)
}
