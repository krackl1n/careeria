package converter

import (
	"net/url"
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
		return nil, status.Error(codes.Internal, "missing file resource timestamp")
	}
	out := timestamppb.New(value.UTC())
	if out.CheckValid() != nil {
		return nil, status.Error(codes.Internal, "invalid file resource timestamp")
	}
	return out, nil
}

func optionalTime(value time.Time) (*timestamppb.Timestamp, error) {
	if value.IsZero() {
		return nil, nil
	}
	return responseTime(value)
}

func responseURL(value string) error {
	u, err := url.Parse(value)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return status.Error(codes.Internal, "invalid signed file URL")
	}
	return nil
}
