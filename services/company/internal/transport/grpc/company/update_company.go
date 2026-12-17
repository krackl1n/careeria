package company

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) UpdateCompany(ctx context.Context, req *pb.UpdateCompanyRequest) (*pb.UpdateCompanyResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("company.UpdateCompany principal: %w", err)
	}

	input, err := converter.ToUpdateCompanyInput(req)
	if err != nil {
		return nil, fmt.Errorf("company.UpdateCompany request: %w", err)
	}

	value, err := h.service.UpdateCompany(ctx, actor, input.CompanyID, input.ExpectedCompany, input.Profile)
	if err != nil {
		return nil, fmt.Errorf("company.UpdateCompany: %w", err)
	}

	response, err := converter.FromUpdateCompanyOutput(value)
	if err != nil {
		return nil, fmt.Errorf("company.UpdateCompany response: %w", err)
	}

	return response, nil
}
