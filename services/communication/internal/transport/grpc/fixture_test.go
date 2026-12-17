package grpc

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	gogrpc "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"github.com/krackl1n/careeria/ctxmeta"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reaction"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	conversationhandler "github.com/krackl1n/careeria/services/communication/internal/transport/grpc/conversation"
	messaginghandler "github.com/krackl1n/careeria/services/communication/internal/transport/grpc/messaging"
)

type invocation struct {
	Method        string
	Actor         uuid.UUID
	Attributes    []any
	RequestID     string
	CorrelationID string
}

type businessStub struct {
	calls            chan invocation
	resultError      error
	handle           func(context.Context) error
	conversation     *conversation.Conversation
	receipt          *readreceipt.ReadReceipt
	message          readmodel.Message
	operation        *sendoperation.Operation
	reaction         *reaction.Reaction
	conversationPage readmodel.ConversationPage
	messagePage      readmodel.MessagePage
	threadPage       readmodel.ThreadPage
	download         attachment.Download
	version          int64
}

func (s *businessStub) record(ctx context.Context, name string, actor uuid.UUID, attributes ...any) error {
	requestID, _ := ctxmeta.RequestID(ctx)
	correlationID, _ := ctxmeta.CorrelationID(ctx)
	s.calls <- invocation{Method: name, Actor: actor, Attributes: attributes, RequestID: requestID, CorrelationID: correlationID}
	if s.handle != nil {
		return s.handle(ctx)
	}

	return s.resultError
}

func (s *businessStub) CreateDirectConversation(ctx context.Context, actorID uuid.UUID, requestID uuid.UUID, peerID uuid.UUID) (*conversation.Conversation, error) {
	if err := s.record(ctx, "CreateDirectConversation", actorID, requestID, peerID); err != nil {
		return nil, err
	}

	return s.conversation, nil
}

func (s *businessStub) CreateContextConversation(
	ctx context.Context,
	actorID uuid.UUID,
	requestID uuid.UUID,
	contextID uuid.UUID,
	kind conversation.Type,
	members []uuid.UUID,
) (*conversation.Conversation, error) {
	if err := s.record(ctx, "CreateContextConversation", actorID, requestID, contextID, kind, members); err != nil {
		return nil, err
	}

	return s.conversation, nil
}

func (s *businessStub) GetConversation(ctx context.Context, actorID uuid.UUID, conversationID uuid.UUID) (*conversation.Conversation, *readreceipt.ReadReceipt, error) {
	if err := s.record(ctx, "GetConversation", actorID, conversationID); err != nil {
		return nil, nil, err
	}

	return s.conversation, s.receipt, nil
}

func (s *businessStub) ListMyConversations(
	ctx context.Context,
	actorID uuid.UUID,
	includeArchived bool,
	limit int,
	cursor *readmodel.ConversationCursor,
) (readmodel.ConversationPage, error) {
	if err := s.record(ctx, "ListMyConversations", actorID, includeArchived, limit, cursor); err != nil {
		return readmodel.ConversationPage{}, err
	}

	return s.conversationPage, nil
}

func (s *businessStub) AddParticipant(ctx context.Context, actorID uuid.UUID, conversationID uuid.UUID, identityID uuid.UUID, expected int64) (*conversation.Conversation, error) {
	if err := s.record(ctx, "AddParticipant", actorID, conversationID, identityID, expected); err != nil {
		return nil, err
	}

	return s.conversation, nil
}

func (s *businessStub) RemoveParticipant(ctx context.Context, actorID uuid.UUID, conversationID uuid.UUID, identityID uuid.UUID, expected int64) (*conversation.Conversation, error) {
	if err := s.record(ctx, "RemoveParticipant", actorID, conversationID, identityID, expected); err != nil {
		return nil, err
	}

	return s.conversation, nil
}

func (s *businessStub) ArchiveConversationForMe(ctx context.Context, actorID uuid.UUID, conversationID uuid.UUID, expected int64) (*conversation.Conversation, error) {
	if err := s.record(ctx, "ArchiveConversationForMe", actorID, conversationID, expected); err != nil {
		return nil, err
	}

	return s.conversation, nil
}

func (s *businessStub) UnarchiveConversationForMe(ctx context.Context, actorID uuid.UUID, conversationID uuid.UUID, expected int64) (*conversation.Conversation, error) {
	if err := s.record(ctx, "UnarchiveConversationForMe", actorID, conversationID, expected); err != nil {
		return nil, err
	}

	return s.conversation, nil
}

func (s *businessStub) CloseConversationToReadOnly(ctx context.Context, actorID uuid.UUID, conversationID uuid.UUID, expected int64) (*conversation.Conversation, error) {
	if err := s.record(ctx, "CloseConversationToReadOnly", actorID, conversationID, expected); err != nil {
		return nil, err
	}

	return s.conversation, nil
}

func (s *businessStub) SendMessage(
	ctx context.Context,
	actorID uuid.UUID,
	conversationID uuid.UUID,
	operationID uuid.UUID,
	expected int64,
	content string,
	fileIDs []uuid.UUID,
	replyID uuid.UUID,
) (*sendoperation.Operation, readmodel.Message, int64, error) {
	if err := s.record(ctx, "SendMessage", actorID, conversationID, operationID, expected, content, fileIDs, replyID); err != nil {
		return nil, readmodel.Message{}, 0, err
	}

	return s.operation, s.message, s.version, nil
}

func (s *businessStub) GetSendOperation(ctx context.Context, actorID uuid.UUID, conversationID uuid.UUID, operationID uuid.UUID) (*sendoperation.Operation, readmodel.Message, int64, error) {
	if err := s.record(ctx, "GetSendOperation", actorID, conversationID, operationID); err != nil {
		return nil, readmodel.Message{}, 0, err
	}

	return s.operation, s.message, s.version, nil
}

func (s *businessStub) GetMessage(ctx context.Context, actorID uuid.UUID, conversationID uuid.UUID, messageID uuid.UUID) (readmodel.Message, error) {
	if err := s.record(ctx, "GetMessage", actorID, conversationID, messageID); err != nil {
		return readmodel.Message{}, err
	}

	return s.message, nil
}

func (s *businessStub) ListMessages(ctx context.Context, actorID uuid.UUID, conversationID uuid.UUID, before int64, after int64, limit int) (readmodel.MessagePage, error) {
	if err := s.record(ctx, "ListMessages", actorID, conversationID, before, after, limit); err != nil {
		return readmodel.MessagePage{}, err
	}

	return s.messagePage, nil
}

func (s *businessStub) ListThreadMessages(ctx context.Context, actorID uuid.UUID, conversationID uuid.UUID, rootID uuid.UUID, after int64, limit int) (readmodel.ThreadPage, error) {
	if err := s.record(ctx, "ListThreadMessages", actorID, conversationID, rootID, after, limit); err != nil {
		return readmodel.ThreadPage{}, err
	}

	return s.threadPage, nil
}

func (s *businessStub) EditMessage(
	ctx context.Context,
	actorID uuid.UUID,
	conversationID uuid.UUID,
	messageID uuid.UUID,
	expectedConversation int64,
	expectedMessage int64,
	content string,
) (readmodel.Message, int64, error) {
	if err := s.record(ctx, "EditMessage", actorID, conversationID, messageID, expectedConversation, expectedMessage, content); err != nil {
		return readmodel.Message{}, 0, err
	}

	return s.message, s.version, nil
}

func (s *businessStub) DeleteMessage(
	ctx context.Context,
	actorID uuid.UUID,
	conversationID uuid.UUID,
	messageID uuid.UUID,
	expectedConversation int64,
	expectedMessage int64,
) (readmodel.Message, int64, error) {
	if err := s.record(ctx, "DeleteMessage", actorID, conversationID, messageID, expectedConversation, expectedMessage); err != nil {
		return readmodel.Message{}, 0, err
	}

	return s.message, s.version, nil
}

func (s *businessStub) MarkMessagesAsRead(ctx context.Context, actorID uuid.UUID, conversationID uuid.UUID, messageID uuid.UUID, expected int64) (*readreceipt.ReadReceipt, int64, error) {
	if err := s.record(ctx, "MarkMessagesAsRead", actorID, conversationID, messageID, expected); err != nil {
		return nil, 0, err
	}

	return s.receipt, s.version, nil
}

func (s *businessStub) AddReaction(
	ctx context.Context,
	actorID uuid.UUID,
	conversationID uuid.UUID,
	messageID uuid.UUID,
	code string,
	expected int64,
) (*reaction.Reaction, int64, error) {
	if err := s.record(ctx, "AddReaction", actorID, conversationID, messageID, code, expected); err != nil {
		return nil, 0, err
	}

	return s.reaction, s.version, nil
}

func (s *businessStub) RemoveReaction(
	ctx context.Context,
	actorID uuid.UUID,
	conversationID uuid.UUID,
	messageID uuid.UUID,
	code string,
	expected int64,
) (bool, int64, error) {
	if err := s.record(ctx, "RemoveReaction", actorID, conversationID, messageID, code, expected); err != nil {
		return false, 0, err
	}

	return true, s.version, nil
}

func (s *businessStub) GetAttachmentDownloadURL(
	ctx context.Context,
	actorID uuid.UUID,
	conversationID uuid.UUID,
	messageID uuid.UUID,
	attachmentID uuid.UUID,
) (attachment.Download, error) {
	if err := s.record(ctx, "GetAttachmentDownloadURL", actorID, conversationID, messageID, attachmentID); err != nil {
		return attachment.Download{}, err
	}

	return s.download, nil
}

type rpcFixture struct {
	actor    uuid.UUID
	peer     uuid.UUID
	stub     *businessStub
	server   *grpcserver.Server
	conn     *gogrpc.ClientConn
	registry *prometheus.Registry
}

func newRPCFixture(t *testing.T, change func(*businessStub), timeout *interceptor.MethodTimeoutConfig) *rpcFixture {
	t.Helper()
	actor, peer := uuid.New(), uuid.New()
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	c, err := conversation.NewContext(
		uuid.New(),
		uuid.New(),
		actor,
		conversation.Application,
		[]uuid.UUID{actor, peer},
		policy.Conversation{MaxParticipants: 10},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	c.Version = 7
	c.NextSequence = 2
	a, err := attachment.New(
		uuid.New(),
		uuid.New(),
		uuid.New(),
		uuid.New(),
		uuid.New(),
		uuid.New(),
		"файл.pdf",
		"application/pdf",
		42,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	m := &message.Message{
		ID:             a.MessageID,
		ConversationID: c.ID,
		SenderID:       actor,
		Sequence:       1,
		Content:        "message",
		Status:         message.Sent,
		Version:        2,
		CreatedAt:      now,
		UpdatedAt:      now,
		Attachments:    []attachment.Attachment{a},
	}

	op := &sendoperation.Operation{
		ID:              uuid.New(),
		ConversationID:  c.ID,
		SenderID:        actor,
		MessageID:       m.ID,
		RequestHash:     "private hash",
		Status:          sendoperation.Sent,
		MessageSequence: m.Sequence,
		Version:         4,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	receipt := &readreceipt.ReadReceipt{ConversationID: c.ID, IdentityID: actor, LastReadSequence: 1, UpdatedAt: now}
	reaction := &reaction.Reaction{MessageID: m.ID, IdentityID: actor, Code: "LIKE", CreatedAt: now}
	view := readmodel.Message{
		Message:          m,
		Reactions:        []readmodel.ReactionSummary{{Code: "LIKE", Count: 1, ReactedByMe: true}},
		ThreadReplyCount: 2,
	}

	stub := &businessStub{
		calls:        make(chan invocation, 32),
		conversation: c,
		message:      view,
		operation:    op,
		receipt:      receipt,
		reaction:     reaction,
		version:      c.Version,
		download:     attachment.Download{URL: "https://files.test/download", ExpiresAt: now.Add(time.Hour)},
		messagePage:  readmodel.MessagePage{Messages: []readmodel.Message{view}, NextBeforeSequence: 1, NextAfterSequence: 2, VisibleFromSequence: 1},
		threadPage:   readmodel.ThreadPage{RootID: m.ID, Messages: []readmodel.Message{view}, NextAfterSequence: 2},
		conversationPage: readmodel.ConversationPage{
			Conversations: []readmodel.ConversationSummary{{
				ID:                  c.ID,
				Type:                c.Type,
				ContextID:           c.ContextID,
				Status:              c.Status,
				Version:             c.Version,
				LastMessageSequence: 1,
				VisibleFromSequence: 1,
				LastReadSequence:    1,
				CreatedAt:           now,
				UpdatedAt:           now,
			}},
			Next: &readmodel.ConversationCursor{UpdatedAt: now, ID: c.ID},
		},
	}

	if change != nil {
		change(stub)
	}

	conversations, err := conversationhandler.NewHandler(stub, 7)
	if err != nil {
		t.Fatal(err)
	}

	messages, err := messaginghandler.NewHandler(stub, 7)
	if err != nil {
		t.Fatal(err)
	}

	registry := prometheus.NewRegistry()
	metrics, err := interceptor.NewMetrics(interceptor.MetricsConfig{Namespace: "careeria", Subsystem: "communication"}, registry)
	if err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server, err := NewServer(grpcserver.Config{Addr: "127.0.0.1:0"}, logger, metrics, conversations, messages, timeout)
	if err != nil {
		t.Fatal(err)
	}

	listener := bufconn.Listen(1 << 20)
	done := make(chan error, 1)
	go func() {
		done <- server.GRPC().Serve(listener)
	}()
	t.Cleanup(func() {
		server.GRPC().Stop()
		_ = listener.Close()
		<-done
	})
	conn, err := gogrpc.NewClient("passthrough:///communication", gogrpc.WithTransportCredentials(insecure.NewCredentials()), gogrpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
		return listener.Dial()
	}))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = conn.Close()
	})
	return &rpcFixture{actor: actor, peer: peer, stub: stub, server: server, conn: conn, registry: registry}
}
