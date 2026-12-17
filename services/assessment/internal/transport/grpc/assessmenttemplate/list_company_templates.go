package assessmenttemplate

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) ListCompanyTemplates(ctx context.Context, req *pb.ListCompanyTemplatesRequest) (*pb.ListCompanyTemplatesResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.ListCompanyTemplates principal: %w", err)
	}

	input, err := converter.ToListCompanyTemplatesInput(req, h.defaultPageSize)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.ListCompanyTemplates request: %w", err)
	}

	value, err := h.service.ListCompanyTemplates(ctx, actor, input.CompanyID, input.Limit, input.Cursor)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.ListCompanyTemplates: %w", err)
	}

	response, err := converter.FromListCompanyTemplatesOutput(value, input.CompanyID)
	if err != nil {
		return nil, fmt.Errorf("assessmenttemplate.ListCompanyTemplates response: %w", err)
	}

	return response, nil
}
