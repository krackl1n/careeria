package notification

import (
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	"github.com/krackl1n/careeria/services/notification/internal/transport/grpc/principal"
)

func (h *Handler) ConnectStream(_ *pb.ConnectStreamRequest, stream grpc.ServerStreamingServer[pb.ConnectStreamResponse]) error {
	ctx := stream.Context()
	actor, err := principal.Actor(ctx)
	if err != nil {
		return fmt.Errorf("ConnectStream principal: %w", err)
	}
	subscription, err := h.service.Subscribe(ctx, actor)
	if err != nil {
		return fmt.Errorf("ConnectStream: %w", err)
	}
	defer subscription.Close()
	if err := stream.Send(&pb.ConnectStreamResponse{Kind: pb.InboxSignalKind_INBOX_SIGNAL_KIND_READY}); err != nil {
		return fmt.Errorf("ConnectStream ready: %w", err)
	}
	ticker := time.NewTicker(h.resyncInterval)
	defer ticker.Stop()
	for {
		var response *pb.ConnectStreamResponse
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-subscription.Done():
			return status.Error(codes.ResourceExhausted, "inbox stream closed; reconnect and refresh inbox")
		case id := <-subscription.Events():
			response = &pb.ConnectStreamResponse{Kind: pb.InboxSignalKind_INBOX_SIGNAL_KIND_NOTIFICATION_AVAILABLE, NotificationId: id.String()}
		case <-ticker.C:
			response = &pb.ConnectStreamResponse{Kind: pb.InboxSignalKind_INBOX_SIGNAL_KIND_RESYNC_REQUIRED}
		}
		if err := stream.Send(response); err != nil {
			return fmt.Errorf("ConnectStream send: %w", err)
		}
	}
}
