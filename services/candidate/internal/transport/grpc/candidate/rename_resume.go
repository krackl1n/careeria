package candidate

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidate/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) RenameResume(ctx context.Context, req *pb.RenameResumeRequest) (*pb.RenameResumeResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, err
	}
	input, err := converter.ToRenameResumeInput(actor, req)
	if err != nil {
		return nil, err
	}
	result, err := h.resumes.RenameResume(ctx, input)
	if err != nil {
		return nil, err
	}
	return converter.ToRenameResumeResponse(result), nil
}
