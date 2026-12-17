package sessionexecution

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) GetMyAssignedAssessments(ctx context.Context, req *pb.GetMyAssignedAssessmentsRequest) (*pb.GetMyAssignedAssessmentsResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.GetMyAssignedAssessments principal: %w", err)
	}

	input, err := converter.ToGetMyAssignedAssessmentsInput(req, actor, h.defaultPageSize)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.GetMyAssignedAssessments request: %w", err)
	}

	value, err := h.service.GetMyAssignedAssessments(ctx, actor, input.Statuses, input.Limit, input.Cursor)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.GetMyAssignedAssessments: %w", err)
	}

	response, err := converter.FromGetMyAssignedAssessmentsOutput(value, actor, input.Statuses)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.GetMyAssignedAssessments response: %w", err)
	}

	return response, nil
}
