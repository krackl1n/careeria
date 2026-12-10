package company

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) BlockCompany(ctx context.Context, req *pb.BlockCompanyRequest) (*pb.BlockCompanyResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("company.BlockCompany principal: %w", err)
	}

	input, err := converter.ToBlockCompanyInput(req)
	if err != nil {
		return nil, fmt.Errorf("company.BlockCompany request: %w", err)
	}

	value, err := h.service.BlockCompany(ctx, actor, input.CompanyID, input.ExpectedCompany, input.Reason)
	if err != nil {
		return nil, fmt.Errorf("company.BlockCompany: %w", err)
	}

	response, err := converter.FromBlockCompanyOutput(value)
	if err != nil {
		return nil, fmt.Errorf("company.BlockCompany response: %w", err)
	}

	return response, nil
}
