package converter

import (
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func requestUUID(text, field string) (uuid.UUID, error) {
	id, err := uuid.Parse(text)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, status.Errorf(codes.InvalidArgument, "%s must be a nonzero UUID", field)
	}

	return id, nil
}

func uuidStrings(ids []uuid.UUID) []string {
	values := make([]string, len(ids))
	for i, id := range ids {
		values[i] = id.String()
	}

	return values
}

func responseTime(t time.Time) (*timestamppb.Timestamp, error) {
	value := timestamppb.New(t.UTC())
	if t.IsZero() || value.CheckValid() != nil {
		return nil, status.Error(codes.Internal, "invalid assessment timestamp")
	}

	return value, nil
}

func optionalTime(t time.Time) (*timestamppb.Timestamp, error) {
	if t.IsZero() {
		return nil, nil
	}

	return responseTime(t)
}

func pageSize(size uint32, defaultSize int) int {
	if size == 0 {
		return defaultSize
	}

	return int(size)
}
