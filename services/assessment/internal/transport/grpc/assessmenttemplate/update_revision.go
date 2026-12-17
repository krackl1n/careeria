package assessmenttemplate

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) UpdateRevision(ctx context.Context, req *pb.UpdateRevisionRequest) (*pb.UpdateRevisionResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.UpdateRevision principal: %w", err)
	}

	input, err := converter.ToUpdateRevisionInput(req)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.UpdateRevision request: %w", err)
	}

	value, err := h.service.UpdateRevision(
		ctx,
		actor,
		input.TemplateID,
		input.RevisionID,
		input.ExpectedVersion,
		input.Configuration,
		input.Tasks,
	)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.UpdateRevision: %w", err)
	}

	response, err := converter.FromUpdateRevisionOutput(value)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.UpdateRevision response: %w", err)
	}

	return response, nil
}
