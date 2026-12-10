package membership

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) SuspendMember(ctx context.Context, req *pb.SuspendMemberRequest) (*pb.SuspendMemberResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("membership.SuspendMember principal: %w", err)
	}

	input, err := converter.ToSuspendMemberInput(req)
	if err != nil {
		return nil, fmt.Errorf("membership.SuspendMember request: %w", err)
	}

	value, version, err := h.service.SuspendMember(
		ctx,
		actor,
		input.CompanyID,
		input.MemberID,
		input.ExpectedCompany,
		input.ExpectedMember,
		input.Reason,
	)
	if err != nil {
		return nil, fmt.Errorf("membership.SuspendMember: %w", err)
	}

	response, err := converter.FromSuspendMemberOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("membership.SuspendMember response: %w", err)
	}

	return response, nil
}
