package membership

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) ListInvitations(ctx context.Context, req *pb.ListInvitationsRequest) (*pb.ListInvitationsResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("membership.ListInvitations principal: %w", err)
	}

	input, err := converter.ToListInvitationsInput(req)
	if err != nil {
		return nil, fmt.Errorf("membership.ListInvitations request: %w", err)
	}

	value, version, err := h.service.ListInvitations(ctx, actor, input.CompanyID, input.Statuses, input.Limit, input.Cursor)
	if err != nil {
		return nil, fmt.Errorf("membership.ListInvitations: %w", err)
	}

	response, err := converter.FromListInvitationsOutput(value, version, input.CompanyID, input.Statuses)
	if err != nil {
		return nil, fmt.Errorf("membership.ListInvitations response: %w", err)
	}

	return response, nil
}
