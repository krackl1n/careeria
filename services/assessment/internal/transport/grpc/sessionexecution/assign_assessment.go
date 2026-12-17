package sessionexecution

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) AssignAssessment(ctx context.Context, req *pb.AssignAssessmentRequest) (*pb.AssignAssessmentResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.AssignAssessment principal: %w", err)
	}

	input, err := converter.ToAssignAssessmentInput(req)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.AssignAssessment request: %w", err)
	}

	value, err := h.service.AssignAssessment(
		ctx,
		actor,
		input.RevisionID,
		input.CandidateID,
		input.ApplicationID,
		input.RequestID,
		input.Reviewers,
		input.ValidUntil,
	)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.AssignAssessment: %w", err)
	}

	response, err := converter.FromAssignAssessmentOutput(value)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.AssignAssessment response: %w", err)
	}

	return response, nil
}
