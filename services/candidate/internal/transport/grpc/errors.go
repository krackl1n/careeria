package grpc

import "github.com/krackl1n/careeria/grpc/interceptor"

type ErrorResolver struct{}

func (ErrorResolver) Resolve(err error) (interceptor.ResolvedError, bool) {
	return (interceptor.ApplicationErrorResolver{Domain: "careeria.candidate"}).Resolve(err)
}
