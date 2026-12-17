package assessmenttemplate

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) PublishRevision(ctx context.Context, req *pb.PublishRevisionRequest) (*pb.PublishRevisionResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.PublishRevision principal: %w", err)
	}

	input, err := converter.ToPublishRevisionInput(req)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.PublishRevision request: %w", err)
	}

	value, err := h.service.PublishRevision(ctx, actor, input.TemplateID, input.RevisionID, input.ExpectedVersion)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.PublishRevision: %w", err)
	}

	response, err := converter.FromPublishRevisionOutput(value)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.PublishRevision response: %w", err)
	}

	return response, nil
}
