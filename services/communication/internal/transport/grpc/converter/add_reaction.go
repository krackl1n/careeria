package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reaction"
)

type AddReactionInput struct {
	ConversationID uuid.UUID
	MessageID      uuid.UUID
	Code           string
	Expected       int64
}

func ToAddReactionInput(req *pb.AddReactionRequest) (AddReactionInput, error) {
	var out AddReactionInput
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

func FromAddReactionOutput(value *reaction.Reaction, version int64) (*pb.AddReactionResponse, error) {
	item, err := Reaction(value)
	if err != nil {
		return nil, err
	}

	return &pb.AddReactionResponse{Reaction: item, ConversationVersion: version}, nil
}
