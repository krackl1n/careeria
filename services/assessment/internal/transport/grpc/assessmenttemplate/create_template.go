package assessmenttemplate

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) CreateTemplate(ctx context.Context, req *pb.CreateTemplateRequest) (*pb.CreateTemplateResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.CreateTemplate principal: %w", err)
	}

	input, err := converter.ToCreateTemplateInput(req)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.CreateTemplate request: %w", err)
	}

	value, first, err := h.service.CreateTemplate(
		ctx,
		actor,
		input.CompanyID,
		input.RequestID,
		input.Title,
		input.Configuration,
	)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.CreateTemplate: %w", err)
	}

	response, err := converter.FromCreateTemplateOutput(value, first)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.CreateTemplate response: %w", err)
	}

	return response, nil
}
