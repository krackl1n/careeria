package identity

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	clientinterceptor "github.com/krackl1n/careeria/grpc/client/interceptor"
	"github.com/krackl1n/careeria/grpc/matcher"
)

type credentials struct{ token string }

func (c credentials) Metadata(context.Context, string) (metadata.MD, error) {
	return metadata.Pairs("authorization", "Bearer "+c.token), nil
}

func ClientInterceptors(cfg Config) ([]grpc.UnaryClientInterceptor, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	method := matcher.MatchMethods(pb.IdentityRecipientService_GetRecipientEmail_FullMethodName)
	return []grpc.UnaryClientInterceptor{
		clientinterceptor.UnaryRequestID(),
		clientinterceptor.UnaryMethodTimeout(clientinterceptor.MethodTimeoutDeps{Provider: func(string) time.Duration { return cfg.Timeout }, Matcher: method}),
		clientinterceptor.UnaryValidation(),
		clientinterceptor.UnaryAuthentication(clientinterceptor.AuthenticationDeps{Provider: credentials{token: cfg.ServiceToken}, Matcher: method}),
	}, nil
}
