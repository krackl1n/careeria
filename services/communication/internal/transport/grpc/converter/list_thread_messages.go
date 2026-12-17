package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
)

type ListThreadMessagesInput struct {
	ConversationID uuid.UUID
	RootID         uuid.UUID
	After          int64
	Limit          int
}

func ToListThreadMessagesInput(req *pb.ListThreadMessagesRequest, defaultSize int) (ListThreadMessagesInput, error) {
	var out ListThreadMessagesInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.ConversationID, err = requestUUID(req.GetConversationId(), "conversation_id")
	if err != nil {
		return out, err
	}

	out.RootID, err = requestUUID(req.GetRootMessageId(), "root_message_id")
	if err != nil {
		return out, err
	}

	out.After = req.GetAfterSequence()
	out.Limit = pageSize(req.GetPageSize(), defaultSize)
	return out, nil
}

func FromListThreadMessagesOutput(value readmodel.ThreadPage) (*pb.ListThreadMessagesResponse, error) {
	items, err := messageViews(value.Messages)
	if err != nil {
		return nil, err
	}

	return &pb.ListThreadMessagesResponse{Messages: items, NextAfterSequence: value.NextAfterSequence}, nil
}
