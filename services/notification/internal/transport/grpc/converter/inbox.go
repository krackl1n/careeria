package converter

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	"github.com/krackl1n/careeria/services/notification/internal/domain/readmodel"
)

type pageToken struct {
	Version   int       `json:"version"`
	Recipient uuid.UUID `json:"recipient"`
	Time      time.Time `json:"time"`
	ID        uuid.UUID `json:"id"`
}

func ToInbox(req *pb.GetInboxRequest, recipient uuid.UUID) (int, *readmodel.Cursor, error) {
	if req == nil {
		return 0, nil, status.Error(codes.InvalidArgument, "inbox request is required")
	}
	if req.PageToken == "" {
		return int(req.PageSize), nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(req.PageToken)
	if err != nil {
		return 0, nil, status.Error(codes.InvalidArgument, "invalid inbox page token")
	}
	var token pageToken
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&token); err != nil {
		return 0, nil, status.Error(codes.InvalidArgument, "invalid inbox page token")
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF || token.Version != 1 || token.Recipient != recipient || token.ID == uuid.Nil || token.Time.IsZero() {
		return 0, nil, status.Error(codes.InvalidArgument, "inbox page token does not match recipient")
	}
	return int(req.PageSize), &readmodel.Cursor{Time: token.Time.UTC(), ID: token.ID}, nil
}

func FromInbox(page readmodel.InboxPage, recipient uuid.UUID) (*pb.GetInboxResponse, error) {
	response := &pb.GetInboxResponse{Notifications: make([]*pb.InAppNotification, 0, len(page.Notifications))}
	for _, item := range page.Notifications {
		if item == nil || item.RecipientID != recipient {
			return nil, status.Error(codes.Internal, "invalid inbox projection")
		}
		response.Notifications = append(
			response.Notifications,
			&pb.InAppNotification{
				Id:            item.ID.String(),
				DeliveryJobId: item.JobID.String(),
				Title:         item.Title,
				Body:          item.Body,
				CreatedAt:     timestamp(item.CreatedAt),
			},
		)
	}
	if page.Next != nil {
		raw, err := json.Marshal(pageToken{Version: 1, Recipient: recipient, Time: page.Next.Time.UTC(), ID: page.Next.ID})
		if err != nil {
			return nil, status.Error(codes.Internal, "could not encode inbox cursor")
		}
		response.NextPageToken = base64.RawURLEncoding.EncodeToString(raw)
	}
	return response, nil
}
