package assessmenttemplate

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) GetRevision(ctx context.Context, req *pb.GetRevisionRequest) (*pb.GetRevisionResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.GetRevision principal: %w", err)
	}

	input, err := converter.ToGetRevisionInput(req)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.GetRevision request: %w", err)
	}

	value, err := h.service.GetRevision(ctx, actor, input.TemplateID, input.RevisionID)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.GetRevision: %w", err)
	}

	response, err := converter.FromGetRevisionOutput(value)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.GetRevision response: %w", err)
	}

	return response, nil
}
