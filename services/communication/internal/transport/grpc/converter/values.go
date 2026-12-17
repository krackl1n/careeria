package converter

import (
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func requestUUID(value, field string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, status.Errorf(codes.InvalidArgument, "%s must be a nonzero UUID", field)
	}

	return id, nil
}

func responseTime(value time.Time) (*timestamppb.Timestamp, error) {
	if value.IsZero() {
		return nil, status.Error(codes.Internal, "missing communication resource timestamp")
	}

	out := timestamppb.New(value.UTC())
	if out.CheckValid() != nil {
		return nil, status.Error(codes.Internal, "invalid communication resource timestamp")
	}

	return out, nil
}

func optionalTime(value time.Time) (*timestamppb.Timestamp, error) {
	if value.IsZero() {
		return nil, nil
	}

	return responseTime(value)
}

func optionalRequestUUID(value *string, field string) (uuid.UUID, error) {
	if value == nil {
		return uuid.Nil, nil
	}

	return requestUUID(*value, field)
}

func responseUUID(id uuid.UUID) *string {
	if id == uuid.Nil {
		return nil
	}

	value := id.String()
	return &value
}

func responseSequence(value int64) *int64 {
	if value == 0 {
		return nil
	}

	return &value
}

func pageSize(value int32, defaultSize int) int {
	if value == 0 {
		return defaultSize
	}

	return int(value)
}
