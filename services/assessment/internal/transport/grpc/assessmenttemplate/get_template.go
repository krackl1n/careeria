package assessmenttemplate

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) GetTemplate(ctx context.Context, req *pb.GetTemplateRequest) (*pb.GetTemplateResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.GetTemplate principal: %w", err)
	}

	input, err := converter.ToGetTemplateInput(req)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.GetTemplate request: %w", err)
	}

	value, err := h.service.GetTemplate(ctx, actor, input.TemplateID)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.GetTemplate: %w", err)
	}

	response, err := converter.FromGetTemplateOutput(value)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.GetTemplate response: %w", err)
	}

	return response, nil
}
