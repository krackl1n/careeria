package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/message"
)

func Message(value *message.Message) (*pb.ConversationMessage, error) {
	if value == nil || value.ID == uuid.Nil || value.ConversationID == uuid.Nil || value.SenderID == uuid.Nil || value.Sequence < 1 || value.Version < 1 {
		return nil, status.Error(codes.Internal, "missing or invalid message")
	}

	state, err := ConversationMessageStatusToProto(value.Status)
	if err != nil {
		return nil, err
	}

	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}

	updated, err := responseTime(value.UpdatedAt)
	if err != nil {
		return nil, err
	}

	edited, err := optionalTime(value.EditedAt)
	if err != nil {
		return nil, err
	}

	deleted, err := optionalTime(value.DeletedAt)
	if err != nil {
		return nil, err
	}

	out := &pb.ConversationMessage{
		Id:               value.ID.String(),
		ConversationId:   value.ConversationID.String(),
		Sequence:         value.Sequence,
		SenderId:         value.SenderID.String(),
		ReplyToMessageId: responseUUID(value.ReplyToMessageID),
		Status:           state,
		Version:          value.Version,
		CreatedAt:        created,
		UpdatedAt:        updated,
		EditedAt:         edited,
		DeletedAt:        deleted,
	}

	if value.Status == message.SoftDeleted {
		return out, nil
	}

	out.Content = value.Content
	out.Attachments = make([]*pb.MessageAttachment, 0, len(value.Attachments))
	for _, a := range value.Attachments {
		if a.MessageID != value.ID {
			return nil, status.Error(codes.Internal, "attachment belongs to another message")
		}

		item, err := Attachment(a)
		if err != nil {
			return nil, err
		}

		out.Attachments = append(out.Attachments, item)
	}

	return out, nil
}
