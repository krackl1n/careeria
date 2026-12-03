package candidate

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidate/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) GetResumeDownloadURL(ctx context.Context, req *pb.GetResumeDownloadURLRequest) (*pb.GetResumeDownloadURLResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, err
	}
	input, err := converter.ToGetResumeDownloadURLInput(actor, req)
	if err != nil {
		return nil, err
	}
	result, err := h.queries.GetResumeDownloadURL(ctx, input.ActorID, input.ResourceID)
	if err != nil {
		return nil, err
	}
	return converter.ToGetResumeDownloadURLResponse(result), nil
}
