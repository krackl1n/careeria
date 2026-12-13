package conversation

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) AddParticipant(ctx context.Context, req *pb.AddParticipantRequest) (*pb.AddParticipantResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("conversation.AddParticipant principal: %w", err)
	}

	input, err := converter.ToAddParticipantInput(req)
	if err != nil {
		return nil, fmt.Errorf("conversation.AddParticipant request: %w", err)
	}

	value, err := h.service.AddParticipant(ctx, actor, input.ConversationID, input.IdentityID, input.Expected)
	if err != nil {
		return nil, fmt.Errorf("conversation.AddParticipant: %w", err)
	}

	response, err := converter.FromAddParticipantOutput(value, input.IdentityID)
	if err != nil {
		return nil, fmt.Errorf("conversation.AddParticipant response: %w", err)
	}

	return response, nil
}
