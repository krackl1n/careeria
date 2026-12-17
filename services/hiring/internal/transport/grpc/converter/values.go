package converter

import (
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func UUID(value, field string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, status.Errorf(codes.InvalidArgument, "%s must be a nonzero UUID", field)
	}
	return id, nil
}

func requestTime(value *timestamppb.Timestamp, field string) (time.Time, error) {
	if value == nil || value.CheckValid() != nil {
		return time.Time{}, status.Errorf(codes.InvalidArgument, "%s must be a valid timestamp", field)
	}
	return value.AsTime(), nil
}

func responseTime(value time.Time) (*timestamppb.Timestamp, error) {
	if value.IsZero() {
		return nil, status.Error(codes.Internal, "missing hiring resource timestamp")
	}
	result := timestamppb.New(value)
	if result.CheckValid() != nil {
		return nil, status.Error(codes.Internal, "invalid hiring resource timestamp")
	}
	return result, nil
}
