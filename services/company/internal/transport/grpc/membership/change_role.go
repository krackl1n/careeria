package membership

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) ChangeRole(ctx context.Context, req *pb.ChangeRoleRequest) (*pb.ChangeRoleResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("membership.ChangeRole principal: %w", err)
	}

	input, err := converter.ToChangeRoleInput(req)
	if err != nil {
		return nil, fmt.Errorf("membership.ChangeRole request: %w", err)
	}

	value, version, err := h.service.ChangeRole(
		ctx,
		actor,
		input.CompanyID,
		input.MemberID,
		input.ExpectedCompany,
		input.ExpectedMember,
		input.Role,
	)
	if err != nil {
		return nil, fmt.Errorf("membership.ChangeRole: %w", err)
	}

	response, err := converter.FromChangeRoleOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("membership.ChangeRole response: %w", err)
	}

	return response, nil
}
