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

func optionalUUID(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}

	return id.String()
}

func requestTime(value *timestamppb.Timestamp, field string) (time.Time, error) {
	if value == nil || value.CheckValid() != nil {
		return time.Time{}, status.Errorf(codes.InvalidArgument, "%s must be a valid timestamp", field)
	}

	return value.AsTime().UTC(), nil
}

func responseTime(value time.Time) (*timestamppb.Timestamp, error) {
	if value.IsZero() {
		return nil, status.Error(codes.Internal, "missing company resource timestamp")
	}
	out := timestamppb.New(value.UTC())
	if out.CheckValid() != nil {
		return nil, status.Error(codes.Internal, "invalid company resource timestamp")
	}

	return out, nil
}

func optionalTime(value time.Time) (*timestamppb.Timestamp, error) {
	if value.IsZero() {
		return nil, nil
	}

	return responseTime(value)
}
