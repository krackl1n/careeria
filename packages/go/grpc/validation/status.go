package validation

import (
	"buf.build/go/protovalidate"
	"errors"
	"strings"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	requestValidationFailed = "request validation failed"
	invalidFieldCode        = "invalid"
)

type allErrors interface {
	AllErrors() []error
}

type fieldError interface {
	Field() string
	Reason() string
}

func StatusError(err error) error {
	if value, ok := status.FromError(err); ok {
		return value.Err()
	}

	violations := fieldViolations(err)
	if len(violations) == 0 {
		return status.Error(codes.InvalidArgument, requestValidationFailed)
	}

	grpcStatus, detailsErr := status.New(
		codes.InvalidArgument,
		requestValidationFailed,
	).WithDetails(&errdetails.BadRequest{FieldViolations: violations})
	if detailsErr != nil {
		return status.Error(codes.InvalidArgument, requestValidationFailed)
	}

	return grpcStatus.Err()
}

func fieldViolations(err error) []*errdetails.BadRequest_FieldViolation {
	var result []*errdetails.BadRequest_FieldViolation
	var invalid *protovalidate.ValidationError
	if errors.As(err, &invalid) {
		for _, violation := range invalid.Violations {
			field := protovalidate.FieldPathString(violation.Proto.GetField())
			if field == "" {
				field = "request"
			}
			result = append(result, &errdetails.BadRequest_FieldViolation{Field: field, Description: violation.Proto.GetMessage(), Reason: invalidFieldCode})
		}
		return result
	}
	appendFieldViolations(err, &result)

	return result
}

func appendFieldViolations(
	err error,
	target *[]*errdetails.BadRequest_FieldViolation,
) {
	if err == nil {
		return
	}

	var multiple allErrors
	if errors.As(err, &multiple) {
		for _, item := range multiple.AllErrors() {
			appendFieldViolations(item, target)
		}
		return
	}

	var field fieldError
	if !errors.As(err, &field) {
		return
	}

	fieldName := strings.TrimSpace(field.Field())
	if fieldName == "" {
		return
	}

	message := strings.TrimSpace(field.Reason())
	if message == "" {
		message = "field is invalid"
	}

	*target = append(*target, &errdetails.BadRequest_FieldViolation{
		Field:       fieldName,
		Reason:      invalidFieldCode,
		Description: message,
	})
}
