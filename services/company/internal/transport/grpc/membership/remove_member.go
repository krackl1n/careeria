package membership

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) RemoveMember(ctx context.Context, req *pb.RemoveMemberRequest) (*pb.RemoveMemberResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("membership.RemoveMember principal: %w", err)
	}

	input, err := converter.ToRemoveMemberInput(req)
	if err != nil {
		return nil, fmt.Errorf("membership.RemoveMember request: %w", err)
	}

	value, version, err := h.service.RemoveMember(
		ctx,
		actor,
		input.CompanyID,
		input.MemberID,
		input.ExpectedCompany,
		input.ExpectedMember,
		input.Reason,
	)
	if err != nil {
		return nil, fmt.Errorf("membership.RemoveMember: %w", err)
	}

	response, err := converter.FromRemoveMemberOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("membership.RemoveMember response: %w", err)
	}

	return response, nil
}
