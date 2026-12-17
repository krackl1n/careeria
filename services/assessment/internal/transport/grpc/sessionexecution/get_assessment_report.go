package sessionexecution

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) GetAssessmentReport(ctx context.Context, req *pb.GetAssessmentReportRequest) (*pb.GetAssessmentReportResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.GetAssessmentReport principal: %w", err)
	}

	input, err := converter.ToGetAssessmentReportInput(req, h.defaultPageSize)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.GetAssessmentReport request: %w", err)
	}

	value, err := h.service.GetAssessmentReport(ctx, actor, input.SessionID, input.Limit, input.Cursor)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.GetAssessmentReport: %w", err)
	}

	response, err := converter.FromGetAssessmentReportOutput(value, input.SessionID)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.GetAssessmentReport response: %w", err)
	}

	return response, nil
}
