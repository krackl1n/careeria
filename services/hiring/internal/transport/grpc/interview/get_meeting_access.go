package interview

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) GetMeetingAccess(ctx context.Context, req *pb.GetMeetingAccessRequest) (*pb.GetMeetingAccessResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("interview.GetMeetingAccess principal: %w", err)
	}
	input, err := converter.ToGetMeetingAccessInput(req)
	if err != nil {
		return nil, fmt.Errorf("interview.GetMeetingAccess request: %w", err)
	}
	result, err := h.service.GetMeetingAccess(ctx, input.InterviewID, actor)
	if err != nil {
		return nil, fmt.Errorf("interview.GetMeetingAccess: %w", err)
	}
	return converter.ToGetMeetingAccessResponse(result)
}
