package notification

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	"github.com/krackl1n/careeria/services/notification/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/notification/internal/transport/grpc/principal"
)

func (h *Handler) GetInbox(ctx context.Context, req *pb.GetInboxRequest) (*pb.GetInboxResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetInbox principal: %w", err)
	}
	limit, cursor, err := converter.ToInbox(req, actor)
	if err != nil {
		return nil, fmt.Errorf("GetInbox request: %w", err)
	}
	page, err := h.service.GetInbox(ctx, actor, limit, cursor)
	if err != nil {
		return nil, fmt.Errorf("GetInbox: %w", err)
	}
	response, err := converter.FromInbox(page, actor)
	if err != nil {
		return nil, fmt.Errorf("GetInbox response: %w", err)
	}
	return response, nil
}
