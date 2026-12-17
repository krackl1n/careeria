package membership

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) GetInvitation(ctx context.Context, req *pb.GetInvitationRequest) (*pb.GetInvitationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("membership.GetInvitation principal: %w", err)
	}

	input, err := converter.ToGetInvitationInput(req)
	if err != nil {
		return nil, fmt.Errorf("membership.GetInvitation request: %w", err)
	}

	value, version, err := h.service.GetInvitation(ctx, actor, input.CompanyID, input.InvitationID)
	if err != nil {
		return nil, fmt.Errorf("membership.GetInvitation: %w", err)
	}

	response, err := converter.FromGetInvitationOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("membership.GetInvitation response: %w", err)
	}

	return response, nil
}
