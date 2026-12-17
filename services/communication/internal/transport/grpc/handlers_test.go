package grpc

import (
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
)

func TestRPCHandlers(t *testing.T) {
	for _, tt := range []struct {
		name       string
		service    string
		request    func(*rpcFixture) proto.Message
		response   func() proto.Message
		attributes func(*rpcFixture) []any
	}{
		{
			name:    "CreateDirectConversation",
			service: "ConversationService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.CreateDirectConversationRequest{OperationId: f.stub.operation.ID.String(), PeerIdentityId: f.peer.String()}
			},
			response: func() proto.Message {
				return &pb.CreateDirectConversationResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.operation.ID, f.peer}
			},
		},
		{
			name:    "CreateContextConversation",
			service: "ConversationService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.CreateContextConversationRequest{
					OperationId:            f.stub.operation.ID.String(),
					ContextId:              f.stub.conversation.ContextID.String(),
					Type:                   pb.ConversationType_CONVERSATION_TYPE_INTERVIEW,
					ParticipantIdentityIds: []string{f.peer.String()},
				}
			},
			response: func() proto.Message {
				return &pb.CreateContextConversationResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.operation.ID, f.stub.conversation.ContextID, conversation.Interview, []uuid.UUID{f.peer}}
			},
		},
		{
			name:    "GetConversation",
			service: "ConversationService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.GetConversationRequest{ConversationId: f.stub.conversation.ID.String()}
			},
			response: func() proto.Message {
				return &pb.GetConversationResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID}
			},
		},
		{
			name:    "ListMyConversations",
			service: "ConversationService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.ListMyConversationsRequest{IncludeArchived: true}
			},
			response: func() proto.Message {
				return &pb.ListMyConversationsResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{true, 7, (*readmodel.ConversationCursor)(nil)}
			},
		},
		{
			name:    "AddParticipant",
			service: "ConversationService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.AddParticipantRequest{
					ConversationId:              f.stub.conversation.ID.String(),
					ParticipantIdentityId:       f.peer.String(),
					ExpectedConversationVersion: 5,
				}
			},
			response: func() proto.Message {
				return &pb.AddParticipantResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, f.peer, int64(5)}
			},
		},
		{
			name:    "RemoveParticipant",
			service: "ConversationService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.RemoveParticipantRequest{
					ConversationId:              f.stub.conversation.ID.String(),
					ParticipantIdentityId:       f.peer.String(),
					ExpectedConversationVersion: 5,
				}
			},
			response: func() proto.Message {
				return &pb.RemoveParticipantResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, f.peer, int64(5)}
			},
		},
		{
			name:    "ArchiveConversationForMe",
			service: "ConversationService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.ArchiveConversationForMeRequest{ConversationId: f.stub.conversation.ID.String(), ExpectedConversationVersion: 5}
			},
			response: func() proto.Message {
				return &pb.ArchiveConversationForMeResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, int64(5)}
			},
		},
		{
			name:    "UnarchiveConversationForMe",
			service: "ConversationService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.UnarchiveConversationForMeRequest{ConversationId: f.stub.conversation.ID.String(), ExpectedConversationVersion: 5}
			},
			response: func() proto.Message {
				return &pb.UnarchiveConversationForMeResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, int64(5)}
			},
		},
		{
			name:    "CloseConversationToReadOnly",
			service: "ConversationService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.CloseConversationToReadOnlyRequest{ConversationId: f.stub.conversation.ID.String(), ExpectedConversationVersion: 5}
			},
			response: func() proto.Message {
				return &pb.CloseConversationToReadOnlyResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, int64(5)}
			},
		},
		{
			name:    "SendMessage",
			service: "MessagingService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.SendMessageRequest{
					ConversationId:              f.stub.conversation.ID.String(),
					OperationId:                 f.stub.operation.ID.String(),
					ExpectedConversationVersion: 5,
					Content:                     "text",
					FileIds:                     []string{f.stub.message.Message.Attachments[0].FileID.String()},
					ReplyToMessageId:            proto.String(f.stub.message.Message.ID.String()),
				}
			},
			response: func() proto.Message {
				return &pb.SendMessageResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{
					f.stub.conversation.ID,
					f.stub.operation.ID,
					int64(5),
					"text",
					[]uuid.UUID{f.stub.message.Message.Attachments[0].FileID},
					f.stub.message.Message.ID,
				}
			},
		},
		{
			name:    "GetSendOperation",
			service: "MessagingService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.GetSendOperationRequest{ConversationId: f.stub.conversation.ID.String(), OperationId: f.stub.operation.ID.String()}
			},
			response: func() proto.Message {
				return &pb.GetSendOperationResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, f.stub.operation.ID}
			},
		},
		{
			name:    "GetMessage",
			service: "MessagingService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.GetMessageRequest{ConversationId: f.stub.conversation.ID.String(), MessageId: f.stub.message.Message.ID.String()}
			},
			response: func() proto.Message {
				return &pb.GetMessageResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, f.stub.message.Message.ID}
			},
		},
		{
			name:    "ListMessages",
			service: "MessagingService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.ListMessagesRequest{ConversationId: f.stub.conversation.ID.String(), BeforeSequence: 8}
			},
			response: func() proto.Message {
				return &pb.ListMessagesResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, int64(8), int64(0), 7}
			},
		},
		{
			name:    "ListThreadMessages",
			service: "MessagingService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.ListThreadMessagesRequest{
					ConversationId: f.stub.conversation.ID.String(),
					RootMessageId:  f.stub.message.Message.ID.String(),
					AfterSequence:  2,
					PageSize:       3,
				}
			},
			response: func() proto.Message {
				return &pb.ListThreadMessagesResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, f.stub.message.Message.ID, int64(2), 3}
			},
		},
		{
			name:    "EditMessage",
			service: "MessagingService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.EditMessageRequest{
					ConversationId:              f.stub.conversation.ID.String(),
					MessageId:                   f.stub.message.Message.ID.String(),
					ExpectedConversationVersion: 5,
					ExpectedMessageVersion:      2,
					Content:                     proto.String(""),
				}
			},
			response: func() proto.Message {
				return &pb.EditMessageResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, f.stub.message.Message.ID, int64(5), int64(2), ""}
			},
		},
		{
			name:    "DeleteMessage",
			service: "MessagingService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.DeleteMessageRequest{
					ConversationId:              f.stub.conversation.ID.String(),
					MessageId:                   f.stub.message.Message.ID.String(),
					ExpectedConversationVersion: 5,
					ExpectedMessageVersion:      2,
				}
			},
			response: func() proto.Message {
				return &pb.DeleteMessageResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, f.stub.message.Message.ID, int64(5), int64(2)}
			},
		},
		{
			name:    "MarkMessagesAsRead",
			service: "MessagingService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.MarkMessagesAsReadRequest{
					ConversationId:              f.stub.conversation.ID.String(),
					LastReadMessageId:           f.stub.message.Message.ID.String(),
					ExpectedConversationVersion: 5,
				}
			},
			response: func() proto.Message {
				return &pb.MarkMessagesAsReadResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, f.stub.message.Message.ID, int64(5)}
			},
		},
		{
			name:    "AddReaction",
			service: "MessagingService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.AddReactionRequest{
					ConversationId:              f.stub.conversation.ID.String(),
					MessageId:                   f.stub.message.Message.ID.String(),
					EmojiCode:                   "LIKE",
					ExpectedConversationVersion: 5,
				}
			},
			response: func() proto.Message {
				return &pb.AddReactionResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, f.stub.message.Message.ID, "LIKE", int64(5)}
			},
		},
		{
			name:    "RemoveReaction",
			service: "MessagingService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.RemoveReactionRequest{
					ConversationId:              f.stub.conversation.ID.String(),
					MessageId:                   f.stub.message.Message.ID.String(),
					EmojiCode:                   "LIKE",
					ExpectedConversationVersion: 5,
				}
			},
			response: func() proto.Message {
				return &pb.RemoveReactionResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, f.stub.message.Message.ID, "LIKE", int64(5)}
			},
		},
		{
			name:    "GetAttachmentDownloadURL",
			service: "MessagingService",
			request: func(f *rpcFixture) proto.Message {
				return &pb.GetAttachmentDownloadURLRequest{
					ConversationId: f.stub.conversation.ID.String(),
					MessageId:      f.stub.message.Message.ID.String(),
					AttachmentId:   f.stub.message.Message.Attachments[0].ID.String(),
				}
			},
			response: func() proto.Message {
				return &pb.GetAttachmentDownloadURLResponse{}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.conversation.ID, f.stub.message.Message.ID, f.stub.message.Message.Attachments[0].ID}
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			ctx := metadata.NewOutgoingContext(
				t.Context(),
				metadata.Pairs("x-principal-sub", f.actor.String(), "x-request-id", "request-123", "x-correlation-id", "correlation-123"),
			)
			response := tt.response()
			err := f.conn.Invoke(ctx, "/careeria.communication.v1."+tt.service+"/"+tt.name, tt.request(f), response)
			if err != nil {
				t.Fatal(err)
			}

			call := <-f.stub.calls
			if call.Method != tt.name || call.Actor != f.actor || !reflect.DeepEqual(call.Attributes, tt.attributes(f)) {
				t.Fatalf("application invocation differs: %+v", call)
			}

			if call.RequestID != "request-123" || call.CorrelationID != "correlation-123" {
				t.Fatal("request metadata lost")
			}

			raw, err := protojson.Marshal(response)
			if err != nil {
				t.Fatal(err)
			}

			if string(raw) == "{}" {
				t.Fatal("empty application response")
			}

			for _, private := range []string{
				"private hash",
				f.stub.message.Message.Attachments[0].BindingID.String(),
				f.stub.message.Message.Attachments[0].BindOperationID.String(),
				f.stub.message.Message.Attachments[0].ReleaseOperationID.String(),
			} {
				if strings.Contains(string(raw), private) {
					t.Fatal("internal binding metadata leaked")
				}
			}
		})
	}
}
