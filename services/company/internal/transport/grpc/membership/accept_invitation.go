package membership

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) AcceptInvitation(ctx context.Context, req *pb.AcceptInvitationRequest) (*pb.AcceptInvitationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("membership.AcceptInvitation principal: %w", err)
	}

	input, err := converter.ToAcceptInvitationInput(req)
	if err != nil {
		return nil, fmt.Errorf("membership.AcceptInvitation request: %w", err)
	}

	value, owner, version, err := h.service.AcceptInvitation(ctx, actor, input.CompanyID, input.InvitationID, input.ExpectedCompany, input.ExpectedInvitation)
	if err != nil {
		return nil, fmt.Errorf("membership.AcceptInvitation: %w", err)
	}

	response, err := converter.FromAcceptInvitationOutput(value, owner, version)
	if err != nil {
		return nil, fmt.Errorf("membership.AcceptInvitation response: %w", err)
	}

	return response, nil
}
