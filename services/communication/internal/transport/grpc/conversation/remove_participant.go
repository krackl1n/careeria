package conversation

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) RemoveParticipant(ctx context.Context, req *pb.RemoveParticipantRequest) (*pb.RemoveParticipantResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("conversation.RemoveParticipant principal: %w", err)
	}

	input, err := converter.ToRemoveParticipantInput(req)
	if err != nil {
		return nil, fmt.Errorf("conversation.RemoveParticipant request: %w", err)
	}

	value, err := h.service.RemoveParticipant(ctx, actor, input.ConversationID, input.IdentityID, input.Expected)
	if err != nil {
		return nil, fmt.Errorf("conversation.RemoveParticipant: %w", err)
	}

	response, err := converter.FromRemoveParticipantOutput(value, input.IdentityID)
	if err != nil {
		return nil, fmt.Errorf("conversation.RemoveParticipant response: %w", err)
	}

	return response, nil
}
