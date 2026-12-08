package interceptor

import (
	"buf.build/go/protovalidate"
	"context"
	"errors"
	"fmt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/krackl1n/careeria/grpc/validation"
	"google.golang.org/grpc"
)

type validateAll interface {
	ValidateAll() error
}

type validate interface {
	Validate() error
}

func UnaryValidation() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if err := validateMessage(req); err != nil {
			return nil, validation.StatusError(err)
		}

		return handler(ctx, req)
	}
}

func StreamValidation() grpc.StreamServerInterceptor {
	return func(
		srv any,
		stream grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		return handler(srv, &validatingServerStream{ServerStream: stream})
	}
}

type validatingServerStream struct {
	grpc.ServerStream
}

func (s *validatingServerStream) RecvMsg(message any) error {
	if err := s.ServerStream.RecvMsg(message); err != nil {
		return err
	}

	if err := validateMessage(message); err != nil {
		return validation.StatusError(err)
	}

	return nil
}

func validateMessage(message any) error {
	var err error
	switch value := message.(type) {
	case validateAll:
		err = value.ValidateAll()
	case validate:
		err = value.Validate()
	}
	if err != nil {
		return err
	}
	if value, ok := message.(proto.Message); ok {
		if err := protovalidate.Validate(value); err != nil {
			var invalid *protovalidate.ValidationError
			if errors.As(err, &invalid) {
				return fmt.Errorf("request constraints: %w", err)
			}
			return status.Error(codes.Internal, "request validator unavailable")
		}
	}
	return nil
}
