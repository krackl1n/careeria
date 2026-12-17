package converter

import (
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
)

type SendMessageInput struct {
	ConversationID uuid.UUID
	OperationID    uuid.UUID
	Expected       int64
	Content        string
	FileIDs        []uuid.UUID
	ReplyID        uuid.UUID
}

func ToSendMessageInput(req *pb.SendMessageRequest) (SendMessageInput, error) {
	var out SendMessageInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.ConversationID, err = requestUUID(req.GetConversationId(), "conversation_id")
	if err != nil {
		return out, err
	}

	out.OperationID, err = requestUUID(req.GetOperationId(), "operation_id")
	if err != nil {
		return out, err
	}

	out.Expected = req.GetExpectedConversationVersion()
	out.Content = req.GetContent()
	out.FileIDs = make([]uuid.UUID, len(req.GetFileIds()))
	for i, value := range req.GetFileIds() {
		out.FileIDs[i], err = requestUUID(value, fmt.Sprintf("file_ids[%d]", i))
		if err != nil {
			return out, err
		}
	}

	out.ReplyID, err = optionalRequestUUID(req.ReplyToMessageId, "reply_to_message_id")
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromSendMessageOutput(operation *sendoperation.Operation, value readmodel.Message, version int64) (*pb.SendMessageResponse, error) {
	op, err := SendOperation(operation)
	if err != nil {
		return nil, err
	}

	item, err := sendResultMessage(operation, value)
	if err != nil {
		return nil, err
	}

	return &pb.SendMessageResponse{Operation: op, Message: item, ConversationVersion: version}, nil
}
