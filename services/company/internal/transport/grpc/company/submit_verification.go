package company

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) SubmitVerification(ctx context.Context, req *pb.SubmitVerificationRequest) (*pb.SubmitVerificationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("company.SubmitVerification principal: %w", err)
	}

	input, err := converter.ToSubmitVerificationInput(req)
	if err != nil {
		return nil, fmt.Errorf("company.SubmitVerification request: %w", err)
	}

	value, version, err := h.service.SubmitVerification(ctx, actor, input.CompanyID, input.RequestID, input.ExpectedCompany)
	if err != nil {
		return nil, fmt.Errorf("company.SubmitVerification: %w", err)
	}

	response, err := converter.FromSubmitVerificationOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("company.SubmitVerification response: %w", err)
	}

	return response, nil
}
