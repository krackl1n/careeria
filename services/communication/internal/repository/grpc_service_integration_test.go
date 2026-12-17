package repository_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	gogrpc "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	transport "github.com/krackl1n/careeria/services/communication/internal/transport/grpc"
	conversationhandler "github.com/krackl1n/careeria/services/communication/internal/transport/grpc/conversation"
	messaginghandler "github.com/krackl1n/careeria/services/communication/internal/transport/grpc/messaging"
)

func TestRPCBusinessFlow(t *testing.T) {
	for _, name := range []string{"create, send, membership boundary, delete, replay"} {
		t.Run(name, func(t *testing.T) {
			f := newServiceFixture(t)
			conversations, err := conversationhandler.NewHandler(f.conversations, 7)
			requireError(t, err, nil)
			messages, err := messaginghandler.NewHandler(f.messaging, 7)
			requireError(t, err, nil)
			metrics, err := interceptor.NewMetrics(interceptor.MetricsConfig{}, prometheus.NewRegistry())
			requireError(t, err, nil)
			logger := slog.New(slog.NewTextHandler(io.Discard, nil))
			server, err := transport.NewServer(grpcserver.Config{Addr: "127.0.0.1:0"}, logger, metrics, conversations, messages, nil)
			requireError(t, err, nil)
			listener := bufconn.Listen(1 << 20)
			done := make(chan error, 1)
			go func() { done <- server.GRPC().Serve(listener) }()
			t.Cleanup(func() { server.GRPC().Stop(); _ = listener.Close(); <-done })
			conn, err := gogrpc.NewClient("passthrough:///communication", gogrpc.WithTransportCredentials(insecure.NewCredentials()), gogrpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
			requireError(t, err, nil)
			t.Cleanup(func() { _ = conn.Close() })
			owner, peer, added := uuid.New(), uuid.New(), uuid.New()
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", owner.String()))
			conversationClient := pb.NewConversationServiceClient(conn)
			messageClient := pb.NewMessagingServiceClient(conn)
			created, err := conversationClient.CreateContextConversation(ctx, &pb.CreateContextConversationRequest{OperationId: uuid.NewString(), Type: pb.ConversationType_CONVERSATION_TYPE_APPLICATION, ContextId: uuid.NewString(), ParticipantIdentityIds: []string{peer.String()}})
			requireError(t, err, nil)
			id := created.Conversation.Id
			old, err := messageClient.SendMessage(ctx, &pb.SendMessageRequest{ConversationId: id, OperationId: uuid.NewString(), ExpectedConversationVersion: created.Conversation.Version, Content: "old private history"})
			requireError(t, err, nil)
			joined, err := conversationClient.AddParticipant(ctx, &pb.AddParticipantRequest{ConversationId: id, ParticipantIdentityId: added.String(), ExpectedConversationVersion: old.ConversationVersion})
			requireError(t, err, nil)
			if joined.Participant.VisibleFromSequence != 2 {
				t.Fatal("wrong joining sequence")
			}
			operationID := uuid.NewString()
			sent, err := messageClient.SendMessage(ctx, &pb.SendMessageRequest{ConversationId: id, OperationId: operationID, ExpectedConversationVersion: joined.ConversationVersion, Content: "new visible history"})
			requireError(t, err, nil)
			addedCtx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", added.String()))
			history, err := messageClient.ListMessages(addedCtx, &pb.ListMessagesRequest{ConversationId: id})
			requireError(t, err, nil)
			if history.VisibleFromSequence != 2 || len(history.Messages) != 1 || history.Messages[0].Message.Id != sent.Message.Message.Id {
				t.Fatal("RPC exposed history preceding membership")
			}
			_, err = messageClient.GetMessage(addedCtx, &pb.GetMessageRequest{ConversationId: id, MessageId: old.Message.Message.Id})
			if status.Code(err) != codes.NotFound {
				t.Fatalf("hidden history result %v", err)
			}
			_, err = messageClient.SendMessage(ctx, &pb.SendMessageRequest{ConversationId: id, OperationId: uuid.NewString(), ExpectedConversationVersion: sent.ConversationVersion})
			if status.Code(err) != codes.InvalidArgument {
				t.Fatal("CEL did not reject empty message")
			}
			var intents int
			requireError(t, f.db.client.Executor(t.Context()).QueryRow(t.Context(), `SELECT count(*) FROM public.message_send_operations`).Scan(&intents), nil)
			if intents != 2 {
				t.Fatal("invalid RPC created intent")
			}
			deleted, err := messageClient.DeleteMessage(ctx, &pb.DeleteMessageRequest{ConversationId: id, MessageId: sent.Message.Message.Id, ExpectedConversationVersion: sent.ConversationVersion, ExpectedMessageVersion: sent.Message.Message.Version})
			requireError(t, err, nil)
			if deleted.Message.Message.Content != "" || deleted.Message.Message.Status != pb.ConversationMessageStatus_CONVERSATION_MESSAGE_STATUS_SOFT_DELETED {
				t.Fatal("RPC deletion retained body")
			}
			replay, err := messageClient.SendMessage(ctx, &pb.SendMessageRequest{ConversationId: id, OperationId: operationID, ExpectedConversationVersion: 1, Content: "new visible history"})
			requireError(t, err, nil)
			if replay.Message.Message.Id != sent.Message.Message.Id || replay.Message.Message.Status != pb.ConversationMessageStatus_CONVERSATION_MESSAGE_STATUS_SOFT_DELETED {
				t.Fatal("RPC replay changed intent or returned stale text")
			}
		})
	}
}
