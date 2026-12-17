package assessmenttemplate

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) CreateRevision(ctx context.Context, req *pb.CreateRevisionRequest) (*pb.CreateRevisionResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.CreateRevision principal: %w", err)
	}

	input, err := converter.ToCreateRevisionInput(req)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.CreateRevision request: %w", err)
	}

	value, version, err := h.service.CreateRevision(
		ctx,
		actor,
		input.TemplateID,
		input.RequestID,
		input.ExpectedTemplateVersion,
		input.Configuration,
	)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.CreateRevision: %w", err)
	}

	response, err := converter.FromCreateRevisionOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.CreateRevision response: %w", err)
	}

	return response, nil
}
