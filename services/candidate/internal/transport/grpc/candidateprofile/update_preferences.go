package candidateprofile

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) UpdatePreferences(ctx context.Context, req *pb.UpdatePreferencesRequest) (*pb.UpdatePreferencesResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, err
	}

	input, err := converter.ToUpdatePreferencesInput(actor, req)
	if err != nil {
		return nil, err
	}

	result, err := h.service.UpdatePreferences(ctx, input)
	if err != nil {
		return nil, err
	}

	return converter.ToUpdatePreferencesResponse(result), nil
}
