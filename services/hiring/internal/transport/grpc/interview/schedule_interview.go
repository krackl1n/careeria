package interview

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) ScheduleInterview(ctx context.Context, req *pb.ScheduleInterviewRequest) (*pb.ScheduleInterviewResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("interview.ScheduleInterview principal: %w", err)
	}
	input, err := converter.ToScheduleInterviewInput(req)
	if err != nil {
		return nil, fmt.Errorf("interview.ScheduleInterview request: %w", err)
	}
	result, err := h.service.ScheduleInterview(
		ctx,
		input.ApplicationID,
		actor,
		input.Type,
		input.Format,
		input.Start,
		input.End,
		input.Participants,
		input.Location,
	)
	if err != nil {
		return nil, fmt.Errorf("interview.ScheduleInterview: %w", err)
	}
	return converter.ToScheduleInterviewResponse(result)
}
