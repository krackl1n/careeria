package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
)

type EditMessageInput struct {
	ConversationID       uuid.UUID
	MessageID            uuid.UUID
	ExpectedConversation int64
	ExpectedMessage      int64
	Content              string
}

func ToEditMessageInput(req *pb.EditMessageRequest) (EditMessageInput, error) {
	var out EditMessageInput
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

	out.ExpectedConversation = req.GetExpectedConversationVersion()
	out.ExpectedMessage = req.GetExpectedMessageVersion()
	out.Content = req.GetContent()
	return out, nil
}

func FromEditMessageOutput(value readmodel.Message, version int64) (*pb.EditMessageResponse, error) {
	item, err := MessageView(value)
	if err != nil {
		return nil, err
	}

	return &pb.EditMessageResponse{Message: item, ConversationVersion: version}, nil
}
