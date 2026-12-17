package company

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) GetCompany(ctx context.Context, req *pb.GetCompanyRequest) (*pb.GetCompanyResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("company.GetCompany principal: %w", err)
	}

	input, err := converter.ToGetCompanyInput(req)
	if err != nil {
		return nil, fmt.Errorf("company.GetCompany request: %w", err)
	}

	value, err := h.service.GetCompany(ctx, actor, input.CompanyID)
	if err != nil {
		return nil, fmt.Errorf("company.GetCompany: %w", err)
	}

	response, err := converter.FromGetCompanyOutput(value)
	if err != nil {
		return nil, fmt.Errorf("company.GetCompany response: %w", err)
	}

	return response, nil
}
