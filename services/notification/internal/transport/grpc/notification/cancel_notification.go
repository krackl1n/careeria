package notification

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	"github.com/krackl1n/careeria/services/notification/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/notification/internal/transport/grpc/principal"
)

func (h *Handler) CancelNotification(ctx context.Context, req *pb.CancelNotificationRequest) (*pb.CancelNotificationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("CancelNotification principal: %w", err)
	}
	id, expected, err := converter.ToCancel(req)
	if err != nil {
		return nil, fmt.Errorf("CancelNotification request: %w", err)
	}
	entity, err := h.service.Cancel(ctx, actor, id, expected)
	if err != nil {
		return nil, fmt.Errorf("CancelNotification: %w", err)
	}
	value, err := converter.FromJob(entity)
	if err != nil {
		return nil, fmt.Errorf("CancelNotification response: %w", err)
	}
	return &pb.CancelNotificationResponse{Job: value}, nil
}
