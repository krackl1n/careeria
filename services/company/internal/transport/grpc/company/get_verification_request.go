package company

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) GetVerificationRequest(ctx context.Context, req *pb.GetVerificationRequestRequest) (*pb.GetVerificationRequestResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("company.GetVerificationRequest principal: %w", err)
	}

	input, err := converter.ToGetVerificationRequestInput(req)
	if err != nil {
		return nil, fmt.Errorf("company.GetVerificationRequest request: %w", err)
	}

	value, version, err := h.service.GetVerificationRequest(ctx, actor, input.CompanyID, input.RequestID)
	if err != nil {
		return nil, fmt.Errorf("company.GetVerificationRequest: %w", err)
	}

	response, err := converter.FromGetVerificationRequestOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("company.GetVerificationRequest response: %w", err)
	}

	return response, nil
}
