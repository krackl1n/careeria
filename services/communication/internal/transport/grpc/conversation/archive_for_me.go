package conversation

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) ArchiveConversationForMe(ctx context.Context, req *pb.ArchiveConversationForMeRequest) (*pb.ArchiveConversationForMeResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("conversation.ArchiveConversationForMe principal: %w", err)
	}

	input, err := converter.ToArchiveConversationForMeInput(req)
	if err != nil {
		return nil, fmt.Errorf("conversation.ArchiveConversationForMe request: %w", err)
	}

	value, err := h.service.ArchiveConversationForMe(ctx, actor, input.ConversationID, input.Expected)
	if err != nil {
		return nil, fmt.Errorf("conversation.ArchiveConversationForMe: %w", err)
	}

	response, err := converter.FromArchiveConversationForMeOutput(value, actor)
	if err != nil {
		return nil, fmt.Errorf("conversation.ArchiveConversationForMe response: %w", err)
	}

	return response, nil
}
