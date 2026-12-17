package membership

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) RevokeInvitation(ctx context.Context, req *pb.RevokeInvitationRequest) (*pb.RevokeInvitationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("membership.RevokeInvitation principal: %w", err)
	}

	input, err := converter.ToRevokeInvitationInput(req)
	if err != nil {
		return nil, fmt.Errorf("membership.RevokeInvitation request: %w", err)
	}

	value, version, err := h.service.RevokeInvitation(ctx, actor, input.CompanyID, input.InvitationID, input.ExpectedCompany, input.ExpectedInvitation)
	if err != nil {
		return nil, fmt.Errorf("membership.RevokeInvitation: %w", err)
	}

	response, err := converter.FromRevokeInvitationOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("membership.RevokeInvitation response: %w", err)
	}

	return response, nil
}
