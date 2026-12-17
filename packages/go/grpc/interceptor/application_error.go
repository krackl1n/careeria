package interceptor

import (
	"errors"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/proto"
)

type applicationError interface {
	error
	Category() string
	Code() string
	Message() string
}

type ApplicationErrorResolver struct{ Domain string }

func (r ApplicationErrorResolver) Resolve(err error) (ResolvedError, bool) {
	var value applicationError
	if !errors.As(err, &value) {
		return ResolvedError{}, false
	}
	return ResolvedError{Code: applicationCode(value.Category()), Message: value.Message(), Details: []proto.Message{&errdetails.ErrorInfo{Reason: value.Code(), Domain: r.Domain}}}, true
}
func applicationCode(value string) codes.Code {
	switch value {
	case "invalid_argument":
		return codes.InvalidArgument
	case "unauthorized":
		return codes.Unauthenticated
	case "forbidden":
		return codes.PermissionDenied
	case "not_found":
		return codes.NotFound
	case "conflict", "failed_precondition":
		return codes.FailedPrecondition
	case "already_exists":
		return codes.AlreadyExists
	case "aborted":
		return codes.Aborted
	case "unavailable":
		return codes.Unavailable
	case "canceled":
		return codes.Canceled
	case "deadline_exceeded":
		return codes.DeadlineExceeded
	default:
		return codes.Internal
	}
}
