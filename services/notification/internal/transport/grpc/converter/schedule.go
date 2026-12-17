package converter

import (
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
)

type ScheduleInput struct {
	RequestID   uuid.UUID
	RecipientID uuid.UUID
	RevisionID  uuid.UUID
	Parameters  content.Parameters
	ScheduledAt time.Time
}

func ToSchedule(req *pb.ScheduleNotificationRequest) (ScheduleInput, error) {
	var input ScheduleInput
	if req == nil || req.ScheduledAt == nil {
		return input, status.Error(codes.InvalidArgument, "notification request and schedule are required")
	}
	var err error
	input.RequestID, err = id(req.CreateRequestId)
	if err != nil {
		return input, err
	}
	input.RecipientID, err = id(req.RecipientId)
	if err != nil {
		return input, err
	}
	input.RevisionID, err = id(req.TemplateRevisionId)
	if err != nil {
		return input, err
	}
	input.Parameters = content.Parameters(req.Parameters)
	input.ScheduledAt = req.ScheduledAt.AsTime().UTC()
	return input, nil
}
