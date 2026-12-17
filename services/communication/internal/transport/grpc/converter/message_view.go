package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
)

func MessageView(value readmodel.Message) (*pb.ConversationMessageView, error) {
	item, err := Message(value.Message)
	if err != nil {
		return nil, err
	}

	if value.ThreadReplyCount < 0 {
		return nil, status.Error(codes.Internal, "invalid thread reply count")
	}

	out := &pb.ConversationMessageView{Message: item, ThreadReplyCount: value.ThreadReplyCount}
	if value.Message.Status == message.SoftDeleted {
		return out, nil
	}

	out.Reactions = make([]*pb.ReactionSummary, 0, len(value.Reactions))
	for _, r := range value.Reactions {
		if r.Count < 1 {
			return nil, status.Error(codes.Internal, "invalid reaction count")
		}

		out.Reactions = append(out.Reactions, &pb.ReactionSummary{EmojiCode: r.Code, Count: r.Count, ReactedByMe: r.ReactedByMe})
	}

	return out, nil
}

func messageViews(values []readmodel.Message) ([]*pb.ConversationMessageView, error) {
	out := make([]*pb.ConversationMessageView, 0, len(values))
	for _, value := range values {
		item, err := MessageView(value)
		if err != nil {
			return nil, err
		}

		out = append(out, item)
	}

	return out, nil
}
