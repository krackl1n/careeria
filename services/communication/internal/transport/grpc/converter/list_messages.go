package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
)

type ListMessagesInput struct {
	ConversationID uuid.UUID
	Before         int64
	After          int64
	Limit          int
}

func ToListMessagesInput(req *pb.ListMessagesRequest, defaultSize int) (ListMessagesInput, error) {
	var out ListMessagesInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.ConversationID, err = requestUUID(req.GetConversationId(), "conversation_id")
	if err != nil {
		return out, err
	}

	out.Before = req.GetBeforeSequence()
	out.After = req.GetAfterSequence()
	out.Limit = pageSize(req.GetPageSize(), defaultSize)
	return out, nil
}

func FromListMessagesOutput(value readmodel.MessagePage) (*pb.ListMessagesResponse, error) {
	items, err := messageViews(value.Messages)
	if err != nil {
		return nil, err
	}

	if value.VisibleFromSequence < 1 {
		return nil, status.Error(codes.Internal, "missing history visibility boundary")
	}

	return &pb.ListMessagesResponse{
		Messages:            items,
		NextBeforeSequence:  value.NextBeforeSequence,
		NextAfterSequence:   value.NextAfterSequence,
		VisibleFromSequence: value.VisibleFromSequence,
	}, nil
}
