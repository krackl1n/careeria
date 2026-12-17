package assessmenttemplate

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) UpdateTemplate(ctx context.Context, req *pb.UpdateTemplateRequest) (*pb.UpdateTemplateResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.UpdateTemplate principal: %w", err)
	}

	input, err := converter.ToUpdateTemplateInput(req)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.UpdateTemplate request: %w", err)
	}

	value, err := h.service.UpdateTemplate(ctx, actor, input.TemplateID, input.ExpectedVersion, input.Title)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.UpdateTemplate: %w", err)
	}

	response, err := converter.FromUpdateTemplateOutput(value)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.UpdateTemplate response: %w", err)
	}

	return response, nil
}
