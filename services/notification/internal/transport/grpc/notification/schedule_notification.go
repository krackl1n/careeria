package notification

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	"github.com/krackl1n/careeria/services/notification/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/notification/internal/transport/grpc/principal"
)

func (h *Handler) ScheduleNotification(ctx context.Context, req *pb.ScheduleNotificationRequest) (*pb.ScheduleNotificationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("ScheduleNotification principal: %w", err)
	}
	input, err := converter.ToSchedule(req)
	if err != nil {
		return nil, fmt.Errorf("ScheduleNotification request: %w", err)
	}
	entity, err := h.service.Schedule(ctx, actor, input.RequestID, input.RecipientID, input.RevisionID, input.Parameters, input.ScheduledAt)
	if err != nil {
		return nil, fmt.Errorf("ScheduleNotification: %w", err)
	}
	value, err := converter.FromJob(entity)
	if err != nil {
		return nil, fmt.Errorf("ScheduleNotification response: %w", err)
	}
	return &pb.ScheduleNotificationResponse{Job: value}, nil
}
