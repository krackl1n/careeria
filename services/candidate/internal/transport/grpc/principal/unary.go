package principal

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/ctxmeta"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// Unary extracts the principal from trusted gateway metadata. Token authentication
// is performed by the gateway; this interceptor makes no network calls.
func Unary(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get("x-principal-sub")
	if len(values) != 1 {
		return nil, domain.ErrUnauthenticated
	}
	id, err := uuid.Parse(values[0])
	if err != nil || id == uuid.Nil {
		return nil, domain.ErrUnauthenticated
	}
	return next(ctxmeta.WithPrincipal(ctx, ctxmeta.Principal{SubjectID: id.String()}), req)
}
