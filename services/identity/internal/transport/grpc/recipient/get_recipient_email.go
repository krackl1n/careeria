package recipient

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	"github.com/krackl1n/careeria/services/identity/internal/transport/grpc/recipient/converter"
)

func (h *Handler) GetRecipientEmail(ctx context.Context, request *pb.GetRecipientEmailRequest) (*pb.GetRecipientEmailResponse, error) {
	id, err := converter.IdentityID(request)
	if err != nil {
		return nil, fmt.Errorf("GetRecipientEmail request: %w", err)
	}
	email, err := h.service.GetEmail(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("GetRecipientEmail: %w", err)
	}
	return converter.EmailResponse(id, email), nil
}
