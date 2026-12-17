package company

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) CreateCompany(ctx context.Context, req *pb.CreateCompanyRequest) (*pb.CreateCompanyResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("company.CreateCompany principal: %w", err)
	}

	input, err := converter.ToCreateCompanyInput(req)
	if err != nil {
		return nil, fmt.Errorf("company.CreateCompany request: %w", err)
	}

	value, owner, err := h.service.CreateCompany(ctx, actor, input.RequestID, input.Profile)
	if err != nil {
		return nil, fmt.Errorf("company.CreateCompany: %w", err)
	}

	response, err := converter.FromCreateCompanyOutput(value, owner)
	if err != nil {
		return nil, fmt.Errorf("company.CreateCompany response: %w", err)
	}

	return response, nil
}
