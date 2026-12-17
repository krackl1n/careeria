package identity

import (
	"context"
	"fmt"
	"strings"
	"time"

	grpcclient "github.com/krackl1n/careeria/grpc/client"
	clientinterceptor "github.com/krackl1n/careeria/grpc/client/interceptor"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func NewConnection(cfg grpcclient.Config, timeout time.Duration, token string, options ...grpc.DialOption) (*grpc.ClientConn, error) {
	if timeout <= 0 || token == "" || strings.ContainsAny(token, " \t\r\n") {
		return nil, fmt.Errorf("identity directory timeout and service credential are required")
	}
	options = append(options, grpc.WithChainUnaryInterceptor(
		clientinterceptor.UnaryRequestID(),
		clientinterceptor.UnaryMethodTimeout(clientinterceptor.MethodTimeoutDeps{Provider: func(string) time.Duration { return timeout }}),
		clientinterceptor.UnaryAuthentication(clientinterceptor.AuthenticationDeps{
			Provider: clientinterceptor.CredentialsProviderFunc(func(context.Context, string) (metadata.MD, error) {
				return metadata.Pairs("authorization", "Bearer "+token), nil
			}),
		}),
		clientinterceptor.UnaryValidation(),
	))
	connection, err := grpcclient.New(cfg, options...)
	if err != nil {
		return nil, fmt.Errorf("create identity directory connection: %w", err)
	}
	return connection, nil
}
