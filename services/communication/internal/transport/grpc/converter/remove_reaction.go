package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
)

type RemoveReactionInput struct {
	ConversationID uuid.UUID
	MessageID      uuid.UUID
	Code           string
	Expected       int64
}

func ToRemoveReactionInput(req *pb.RemoveReactionRequest) (RemoveReactionInput, error) {
	var out RemoveReactionInput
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

	out.Code = req.GetEmojiCode()
	out.Expected = req.GetExpectedConversationVersion()
	return out, nil
}

func FromRemoveReactionOutput(changed bool, version int64) (*pb.RemoveReactionResponse, error) {
	return &pb.RemoveReactionResponse{Removed: changed, ConversationVersion: version}, nil
}
