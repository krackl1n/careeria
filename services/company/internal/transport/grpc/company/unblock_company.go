package company

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) UnblockCompany(ctx context.Context, req *pb.UnblockCompanyRequest) (*pb.UnblockCompanyResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("company.UnblockCompany principal: %w", err)
	}

	input, err := converter.ToUnblockCompanyInput(req)
	if err != nil {
		return nil, fmt.Errorf("company.UnblockCompany request: %w", err)
	}

	value, err := h.service.UnblockCompany(ctx, actor, input.CompanyID, input.ExpectedCompany, input.Reason)
	if err != nil {
		return nil, fmt.Errorf("company.UnblockCompany: %w", err)
	}

	response, err := converter.FromUnblockCompanyOutput(value)
	if err != nil {
		return nil, fmt.Errorf("company.UnblockCompany response: %w", err)
	}

	return response, nil
}
