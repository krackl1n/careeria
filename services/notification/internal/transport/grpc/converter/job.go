package converter

import (
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	"github.com/krackl1n/careeria/services/notification/internal/domain/job"
)

func timestamp(value time.Time) *timestamppb.Timestamp {
	if value.IsZero() {
		return nil
	}
	return timestamppb.New(value.UTC())
}

func FromJob(entity *job.Job) (*pb.NotificationDeliveryJob, error) {
	if entity == nil {
		return nil, status.Error(codes.Internal, "notification job is missing")
	}
	value, ok := pb.DeliveryStatus_value["DELIVERY_STATUS_"+string(entity.Status)]
	if !ok {
		return nil, status.Error(codes.Internal, "notification job status is unknown")
	}
	return &pb.NotificationDeliveryJob{
		Id:                 entity.ID.String(),
		RecipientId:        entity.RecipientID.String(),
		TemplateRevisionId: entity.RevisionID.String(),
		Status:             pb.DeliveryStatus(value),
		ScheduledAt:        timestamp(entity.ScheduledAt),
		NextAttemptAt:      timestamp(entity.NextAttemptAt),
		AttemptCount:       int32(entity.AttemptCount),
		Version:            entity.Version,
		CreatedAt:          timestamp(entity.CreatedAt),
		UpdatedAt:          timestamp(entity.UpdatedAt),
	}, nil
}
