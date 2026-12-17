package membership

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) GrantOwnership(ctx context.Context, req *pb.GrantOwnershipRequest) (*pb.GrantOwnershipResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("membership.GrantOwnership principal: %w", err)
	}

	input, err := converter.ToGrantOwnershipInput(req)
	if err != nil {
		return nil, fmt.Errorf("membership.GrantOwnership request: %w", err)
	}

	value, version, err := h.service.GrantOwnership(ctx, actor, input.CompanyID, input.MemberID, input.ExpectedCompany, input.ExpectedMember)
	if err != nil {
		return nil, fmt.Errorf("membership.GrantOwnership: %w", err)
	}

	response, err := converter.FromGrantOwnershipOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("membership.GrantOwnership response: %w", err)
	}

	return response, nil
}
