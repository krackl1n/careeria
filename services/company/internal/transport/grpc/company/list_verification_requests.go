package company

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) ListVerificationRequests(ctx context.Context, req *pb.ListVerificationRequestsRequest) (*pb.ListVerificationRequestsResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("company.ListVerificationRequests principal: %w", err)
	}

	input, err := converter.ToListVerificationRequestsInput(req)
	if err != nil {
		return nil, fmt.Errorf("company.ListVerificationRequests request: %w", err)
	}

	value, version, err := h.service.ListVerificationRequests(ctx, actor, input.CompanyID, input.Statuses, input.Limit, input.BeforeOrdinal)
	if err != nil {
		return nil, fmt.Errorf("company.ListVerificationRequests: %w", err)
	}

	response, err := converter.FromListVerificationRequestsOutput(value, version, input.CompanyID, input.Statuses)
	if err != nil {
		return nil, fmt.Errorf("company.ListVerificationRequests response: %w", err)
	}

	return response, nil
}
