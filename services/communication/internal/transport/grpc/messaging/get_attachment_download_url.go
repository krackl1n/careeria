package messaging

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/communication/internal/transport/grpc/principal"
)

func (h *Handler) GetAttachmentDownloadURL(ctx context.Context, req *pb.GetAttachmentDownloadURLRequest) (*pb.GetAttachmentDownloadURLResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("messaging.GetAttachmentDownloadURL principal: %w", err)
	}

	input, err := converter.ToGetAttachmentDownloadURLInput(req)
	if err != nil {
		return nil, fmt.Errorf("messaging.GetAttachmentDownloadURL request: %w", err)
	}

	value, err := h.service.GetAttachmentDownloadURL(ctx, actor, input.ConversationID, input.MessageID, input.AttachmentID)
	if err != nil {
		return nil, fmt.Errorf("messaging.GetAttachmentDownloadURL: %w", err)
	}

	response, err := converter.FromGetAttachmentDownloadURLOutput(value)
	if err != nil {
		return nil, fmt.Errorf("messaging.GetAttachmentDownloadURL response: %w", err)
	}

	return response, nil
}
