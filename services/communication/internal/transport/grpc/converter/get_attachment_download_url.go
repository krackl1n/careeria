package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
)

type GetAttachmentDownloadURLInput struct {
	ConversationID uuid.UUID
	MessageID      uuid.UUID
	AttachmentID   uuid.UUID
}

func ToGetAttachmentDownloadURLInput(req *pb.GetAttachmentDownloadURLRequest) (GetAttachmentDownloadURLInput, error) {
	var out GetAttachmentDownloadURLInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.ConversationID, err = requestUUID(req.GetConversationId(), "conversation_id")
	if err != nil {
		return out, err
	}

	out.MessageID, err = requestUUID(req.GetMessageId(), "message_id")
	if err != nil {
		return out, err
	}

	out.AttachmentID, err = requestUUID(req.GetAttachmentId(), "attachment_id")
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromGetAttachmentDownloadURLOutput(value attachment.Download) (*pb.GetAttachmentDownloadURLResponse, error) {
	expires, err := responseTime(value.ExpiresAt)
	if err != nil {
		return nil, err
	}

	if value.URL == "" {
		return nil, status.Error(codes.Internal, "missing download URL")
	}

	return &pb.GetAttachmentDownloadURLResponse{Url: value.URL, ExpiresAt: expires}, nil
}
