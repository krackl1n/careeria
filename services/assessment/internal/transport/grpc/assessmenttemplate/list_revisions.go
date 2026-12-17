package assessmenttemplate

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) ListRevisions(ctx context.Context, req *pb.ListRevisionsRequest) (*pb.ListRevisionsResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.ListRevisions principal: %w", err)
	}

	input, err := converter.ToListRevisionsInput(req, h.defaultPageSize)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.ListRevisions request: %w", err)
	}

	value, err := h.service.ListRevisions(ctx, actor, input.TemplateID, input.Limit, input.BeforeOrdinal)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.ListRevisions: %w", err)
	}

	response, err := converter.FromListRevisionsOutput(value, input.TemplateID)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.ListRevisions response: %w", err)
	}

	return response, nil
}
