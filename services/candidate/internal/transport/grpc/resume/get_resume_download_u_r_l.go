package resume

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) GetResumeDownloadURL(ctx context.Context, req *pb.GetResumeDownloadURLRequest) (*pb.GetResumeDownloadURLResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("resume.GetResumeDownloadURL", err)
	}

	input, err := converter.ToGetResumeDownloadURLInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("resume.GetResumeDownloadURL", err)
	}

	result, err := h.downloads.GetResumeDownloadURL(ctx, input.ActorID, input.ResourceID)
	if err != nil {
		return nil, apperr.Wrap("resume.GetResumeDownloadURL", err)
	}

	return converter.ToGetResumeDownloadURLResponse(result), nil
}
