package rpcclient

import (
	"context"
	client "github.com/krackl1n/careeria/grpc/client/interceptor"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"time"
)

func Interceptors(timeout time.Duration, credentials metadata.MD) []grpc.UnaryClientInterceptor {
	chain := []grpc.UnaryClientInterceptor{client.UnaryRequestID(), client.UnaryMethodTimeout(client.MethodTimeoutDeps{Provider: func(string) time.Duration { return timeout }}), client.UnaryValidation()}
	if len(credentials) > 0 {
		chain = append(chain, client.UnaryAuthentication(client.AuthenticationDeps{Provider: client.CredentialsProviderFunc(func(context.Context, string) (metadata.MD, error) { return credentials.Copy(), nil })}))
	}
	return chain
}
