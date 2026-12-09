package authentication

import (
	"context"
	"strings"

	"github.com/krackl1n/careeria/ctxmeta"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type ForwardedPrincipal struct {
	Header   string
	Optional bool
}

func (a ForwardedPrincipal) Authenticate(ctx context.Context, _ string) (ctxmeta.Principal, error) {
	header := a.Header
	if header == "" {
		header = "x-principal-sub"
	}
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get(header)
	if len(values) == 0 && a.Optional {
		return ctxmeta.Principal{}, nil
	}
	if len(values) != 1 || strings.TrimSpace(values[0]) == "" {
		return ctxmeta.Principal{}, status.Error(codes.Unauthenticated, "invalid forwarded principal")
	}
	return ctxmeta.Principal{SubjectID: values[0]}, nil
}
