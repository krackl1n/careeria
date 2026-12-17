package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
)

type ListMyConversationsInput struct {
	IncludeArchived bool
	Limit           int
	Cursor          *readmodel.ConversationCursor
}

func ToListMyConversationsInput(req *pb.ListMyConversationsRequest, actorID uuid.UUID, defaultSize int) (ListMyConversationsInput, error) {
	var out ListMyConversationsInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.IncludeArchived = req.GetIncludeArchived()
	out.Limit = pageSize(req.GetPageSize(), defaultSize)
	out.Cursor, err = decodeConversationCursor(req.GetPageToken(), actorID, out.IncludeArchived)
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromListMyConversationsOutput(value readmodel.ConversationPage, actorID uuid.UUID, includeArchived bool) (*pb.ListMyConversationsResponse, error) {
	items := make([]*pb.ConversationSummary, 0, len(value.Conversations))
	for _, summary := range value.Conversations {
		item, err := ConversationSummary(summary)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	token, err := encodeConversationCursor(value.Next, actorID, includeArchived)
	if err != nil {
		return nil, err
	}

	return &pb.ListMyConversationsResponse{Conversations: items, NextPageToken: token}, nil
}
