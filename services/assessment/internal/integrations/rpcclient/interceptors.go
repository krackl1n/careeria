package rpcclient

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/krackl1n/careeria/ctxmeta"
	client "github.com/krackl1n/careeria/grpc/client/interceptor"
)

func ForwardPrincipal(ctx context.Context, _ string) (metadata.MD, error) {
	principal, ok := ctxmeta.PrincipalFromContext(ctx)
	if !ok || principal.SubjectID == "" {
		return nil, fmt.Errorf("trusted principal is required")
	}
	return metadata.Pairs("x-principal-sub", principal.SubjectID), nil
}

func Credentials(key, value string) client.CredentialsProviderFunc {
	return func(context.Context, string) (metadata.MD, error) {
		return metadata.Pairs(key, value), nil
	}
}

func Interceptors(timeout time.Duration, credentials client.CredentialsProviderFunc) grpc.DialOption {
	return grpc.WithChainUnaryInterceptor(
		client.UnaryRequestID(),
		client.UnaryMethodTimeout(client.MethodTimeoutDeps{Provider: func(string) time.Duration { return timeout }}),
		client.UnaryValidation(),
		client.UnaryAuthentication(client.AuthenticationDeps{Provider: credentials}),
	)
}
