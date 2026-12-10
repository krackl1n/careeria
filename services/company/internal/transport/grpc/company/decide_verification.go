package company

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) DecideVerification(ctx context.Context, req *pb.DecideVerificationRequest) (*pb.DecideVerificationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("company.DecideVerification principal: %w", err)
	}

	input, err := converter.ToDecideVerificationInput(req)
	if err != nil {
		return nil, fmt.Errorf("company.DecideVerification request: %w", err)
	}

	value, version, err := h.service.DecideVerification(
		ctx,
		actor,
		input.CompanyID,
		input.RequestID,
		input.ExpectedCompany,
		input.ExpectedRequest,
		input.Decision,
		input.Reason,
	)
	if err != nil {
		return nil, fmt.Errorf("company.DecideVerification: %w", err)
	}

	response, err := converter.FromDecideVerificationOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("company.DecideVerification response: %w", err)
	}

	return response, nil
}
