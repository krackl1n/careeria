package grpc

import (
	"context"
	"errors"

	"github.com/krackl1n/careeria/grpc/interceptor"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"google.golang.org/grpc/codes"
)

type ErrorResolver struct{}

func (ErrorResolver) Resolve(err error) (interceptor.ResolvedError, bool) {
	var code codes.Code
	var message string
	switch {
	case errors.Is(err, context.Canceled):
		code = codes.Canceled
		message = "request canceled"
	case errors.Is(err, context.DeadlineExceeded):
		code = codes.DeadlineExceeded
		message = "deadline exceeded"
	case errors.Is(err, domain.ErrDependency):
		code = codes.Unavailable
		message = "candidate dependency unavailable"
	case errors.Is(err, domain.ErrUnauthenticated):
		code = codes.Unauthenticated
		message = "authenticated principal is required"
	case errors.Is(err, domain.ErrInvalid):
		code = codes.InvalidArgument
		message = "invalid candidate request"
	case errors.Is(err, domain.ErrNotFound):
		code = codes.NotFound
		message = "candidate resource not found"
	case errors.Is(err, domain.ErrIdempotencyConflict):
		code = codes.AlreadyExists
		message = "operation key reused with different input"
	case errors.Is(err, domain.ErrConflict):
		code = codes.Aborted
		message = "candidate version conflict"
	case errors.Is(err, domain.ErrState):
		code = codes.FailedPrecondition
		message = "operation is not allowed in current state"
	default:
		return interceptor.ResolvedError{}, false
	}

	return interceptor.ResolvedError{
		Code:    code,
		Message: message,
	}, true
}
