package membership

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) InviteMember(ctx context.Context, req *pb.InviteMemberRequest) (*pb.InviteMemberResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("membership.InviteMember principal: %w", err)
	}

	input, err := converter.ToInviteMemberInput(req)
	if err != nil {
		return nil, fmt.Errorf("membership.InviteMember request: %w", err)
	}

	value, version, err := h.service.InviteMember(
		ctx,
		actor,
		input.CompanyID,
		input.RequestID,
		input.InviteeID,
		input.ExpectedCompany,
		input.ProposedRole,
		input.ExpiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("membership.InviteMember: %w", err)
	}

	response, err := converter.FromInviteMemberOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("membership.InviteMember response: %w", err)
	}

	return response, nil
}
