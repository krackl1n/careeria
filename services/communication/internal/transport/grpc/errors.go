package grpc

import "github.com/krackl1n/careeria/grpc/interceptor"

func NewErrorResolver() interceptor.ErrorResolver {
	return interceptor.ApplicationErrorResolver{Domain: "careeria.communication"}
}
