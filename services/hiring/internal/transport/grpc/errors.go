package grpc

import grpcinterceptor "github.com/krackl1n/careeria/grpc/interceptor"

type ErrorResolver struct{}

func NewErrorResolver() *ErrorResolver { return &ErrorResolver{} }
func (*ErrorResolver) Resolve(err error) (grpcinterceptor.ResolvedError, bool) {
	return (grpcinterceptor.ApplicationErrorResolver{Domain: "careeria.hiring"}).Resolve(err)
}
