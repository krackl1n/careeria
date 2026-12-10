package membership

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) RestoreMember(ctx context.Context, req *pb.RestoreMemberRequest) (*pb.RestoreMemberResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("membership.RestoreMember principal: %w", err)
	}

	input, err := converter.ToRestoreMemberInput(req)
	if err != nil {
		return nil, fmt.Errorf("membership.RestoreMember request: %w", err)
	}

	value, version, err := h.service.RestoreMember(ctx, actor, input.CompanyID, input.MemberID, input.ExpectedCompany, input.ExpectedMember)
	if err != nil {
		return nil, fmt.Errorf("membership.RestoreMember: %w", err)
	}

	response, err := converter.FromRestoreMemberOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("membership.RestoreMember response: %w", err)
	}

	return response, nil
}
