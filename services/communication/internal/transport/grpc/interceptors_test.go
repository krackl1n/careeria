package grpc

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/grpc/interceptor"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func TestRPCPrincipal(t *testing.T) {
	for _, tt := range []struct {
		name   string
		values []string
		want   codes.Code
	}{
		{name: "missing", want: codes.Unauthenticated},
		{name: "malformed", values: []string{"not-uuid"}, want: codes.Unauthenticated},
		{name: "zero", values: []string{uuid.Nil.String()}, want: codes.Unauthenticated},
		{name: "multiple", values: []string{uuid.NewString(), uuid.NewString()}, want: codes.Unauthenticated},
		{name: "trusted", values: []string{uuid.NewString()}, want: codes.OK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			if tt.want == codes.OK {
				tt.values = []string{f.actor.String()}
			}

			ctx := metadata.NewOutgoingContext(t.Context(), metadata.MD{"x-principal-sub": tt.values})
			_, err := pb.NewConversationServiceClient(f.conn).GetConversation(ctx, &pb.GetConversationRequest{ConversationId: f.stub.conversation.ID.String()})
			if tt.want == codes.OK {
				if err != nil {
					t.Fatal(err)
				}

				call := <-f.stub.calls
				if call.Actor.String() != tt.values[0] {
					t.Fatal("wrong trusted actor")
				}

				return
			}

			if status.Code(err) != tt.want {
				t.Fatalf("principal result %v", err)
			}

			if len(f.stub.calls) != 0 {
				t.Fatal("invalid identity reached service")
			}
		})
	}
}

func TestRPCValidation(t *testing.T) {
	for _, tt := range []struct {
		name     string
		method   string
		request  func(*rpcFixture) proto.Message
		response func() proto.Message
	}{
		{
			name:   "invalid UUID",
			method: pb.ConversationService_GetConversation_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.GetConversationRequest{ConversationId: "invalid"}
			},
			response: func() proto.Message {
				return &pb.GetConversationResponse{}
			},
		},
		{
			name:   "missing CAS",
			method: pb.MessagingService_DeleteMessage_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.DeleteMessageRequest{
					ConversationId:         f.stub.conversation.ID.String(),
					MessageId:              f.stub.message.Message.ID.String(),
					ExpectedMessageVersion: 1,
				}
			},
			response: func() proto.Message {
				return &pb.DeleteMessageResponse{}
			},
		},
		{
			name:   "empty body CEL",
			method: pb.MessagingService_SendMessage_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.SendMessageRequest{
					ConversationId:              f.stub.conversation.ID.String(),
					OperationId:                 uuid.NewString(),
					ExpectedConversationVersion: 1,
				}
			},
			response: func() proto.Message {
				return &pb.SendMessageResponse{}
			},
		},
		{
			name:   "edit presence CEL",
			method: pb.MessagingService_EditMessage_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.EditMessageRequest{
					ConversationId:              f.stub.conversation.ID.String(),
					MessageId:                   f.stub.message.Message.ID.String(),
					ExpectedConversationVersion: 1,
					ExpectedMessageVersion:      1,
				}
			},
			response: func() proto.Message {
				return &pb.EditMessageResponse{}
			},
		},
		{
			name:   "ambiguous sequence CEL",
			method: pb.MessagingService_ListMessages_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.ListMessagesRequest{ConversationId: f.stub.conversation.ID.String(), BeforeSequence: 2, AfterSequence: 1}
			},
			response: func() proto.Message {
				return &pb.ListMessagesResponse{}
			},
		},
		{
			name:   "duplicate files",
			method: pb.MessagingService_SendMessage_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				id := uuid.NewString()
				return &pb.SendMessageRequest{
					ConversationId:              f.stub.conversation.ID.String(),
					OperationId:                 uuid.NewString(),
					ExpectedConversationVersion: 1,
					FileIds:                     []string{id, id},
				}
			},
			response: func() proto.Message {
				return &pb.SendMessageResponse{}
			},
		},
		{
			name:   "oversized page",
			method: pb.MessagingService_ListMessages_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.ListMessagesRequest{ConversationId: f.stub.conversation.ID.String(), PageSize: 101}
			},
			response: func() proto.Message {
				return &pb.ListMessagesResponse{}
			},
		},
		{
			name:   "context type restriction",
			method: pb.ConversationService_CreateContextConversation_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.CreateContextConversationRequest{
					OperationId:            uuid.NewString(),
					Type:                   pb.ConversationType_CONVERSATION_TYPE_DIRECT,
					ContextId:              uuid.NewString(),
					ParticipantIdentityIds: []string{f.peer.String()},
				}
			},
			response: func() proto.Message {
				return &pb.CreateContextConversationResponse{}
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			err := f.conn.Invoke(ctx, tt.method, tt.request(f), tt.response())
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("validation result: %v", err)
			}

			if len(f.stub.calls) != 0 {
				t.Fatal("invalid request reached service")
			}

			found := false
			for _, detail := range status.Convert(err).Details() {
				if _, ok := detail.(*errdetails.BadRequest); ok {
					found = true
				}
			}

			if !found {
				t.Fatal("validation field details missing")
			}
		})
	}
}

func TestRPCApplicationErrors(t *testing.T) {
	for _, tt := range []struct {
		name string
		kind apperr.Kind
		code codes.Code
	}{
		{"invalid", apperr.InvalidArgument, codes.InvalidArgument},
		{"unauthorized", apperr.Unauthorized, codes.Unauthenticated},
		{"forbidden", apperr.Forbidden, codes.PermissionDenied},
		{"not found", apperr.NotFound, codes.NotFound},
		{"duplicate", apperr.AlreadyExists, codes.AlreadyExists},
		{"conflict", apperr.Aborted, codes.Aborted},
		{"state", apperr.FailedPrecondition, codes.FailedPrecondition},
		{"unavailable", apperr.Unavailable, codes.Unavailable},
		{"internal", apperr.Internal, codes.Internal},
		{"canceled", apperr.Canceled, codes.Canceled},
		{"deadline", apperr.DeadlineExceeded, codes.DeadlineExceeded},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newRPCFixture(t, func(s *businessStub) {
				s.resultError = fmt.Errorf(
					"private orchestration context: %w",
					apperr.New(tt.kind, "communication_test_reason", "public message", errors.New("private storage detail")),
				)
			}, nil)
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			_, err := pb.NewConversationServiceClient(f.conn).GetConversation(ctx, &pb.GetConversationRequest{ConversationId: f.stub.conversation.ID.String()})
			if status.Code(err) != tt.code || strings.Contains(err.Error(), "private") {
				t.Fatalf("mapped error %v", err)
			}

			found := false
			for _, detail := range status.Convert(err).Details() {
				if info, ok := detail.(*errdetails.ErrorInfo); ok && info.Reason == "communication_test_reason" && info.Domain == "careeria.communication" {
					found = true
				}
			}

			if !found {
				t.Fatal("application reason lost")
			}
		})
	}
}

func TestRPCRecovery(t *testing.T) {
	for _, tt := range []struct {
		name     string
		nilValue bool
		handle   func(context.Context) error
	}{
		{name: "panic", handle: func(context.Context) error {
			panic("private panic detail")
		}},
		{
			name: "unexpected error",
			handle: func(context.Context) error {
				return errors.New("private storage error")
			},
		},
		{name: "missing response", nilValue: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newRPCFixture(t, func(s *businessStub) {
				s.handle = tt.handle
				if tt.nilValue {
					s.conversation = nil
				}
			}, nil)
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			_, err := pb.NewConversationServiceClient(f.conn).GetConversation(ctx, &pb.GetConversationRequest{ConversationId: uuid.NewString()})
			if status.Code(err) != codes.Internal || strings.Contains(err.Error(), "private") {
				t.Fatalf("recovery error: %v", err)
			}
		})
	}
}

type methodTimeout struct{ value time.Duration }

func (t methodTimeout) Timeout(string) time.Duration {
	return t.value
}

func TestRPCMethodTimeout(t *testing.T) {
	for _, tt := range []struct {
		name     string
		duration time.Duration
		wait     bool
		want     codes.Code
	}{
		{"deadline propagated", 100 * time.Millisecond, true, codes.DeadlineExceeded},
		{"disabled", 0, false, codes.OK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			observed := make(chan bool, 1)
			f := newRPCFixture(t, func(s *businessStub) {
				s.handle = func(ctx context.Context) error {
					_, ok := ctx.Deadline()
					observed <- ok
					if tt.wait {
						<-ctx.Done()
						return ctx.Err()
					}

					return nil
				}
			}, &interceptor.MethodTimeoutConfig{Provider: methodTimeout{tt.duration}})
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			_, err := pb.NewConversationServiceClient(f.conn).GetConversation(ctx, &pb.GetConversationRequest{ConversationId: f.stub.conversation.ID.String()})
			if status.Code(err) != tt.want {
				t.Fatal(err)
			}

			if <-observed != tt.wait {
				t.Fatal("deadline context differs")
			}
		})
	}
}

func TestRPCMetricsAndRegistration(t *testing.T) {
	for _, name := range []string{pb.ConversationService_ServiceDesc.ServiceName, pb.MessagingService_ServiceDesc.ServiceName} {
		t.Run(name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			info := f.server.GRPC().GetServiceInfo()
			if len(info) != 2 {
				t.Fatal("unexpected service registration")
			}

			if _, ok := info[name]; !ok {
				t.Fatal("missing communication service")
			}

			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			_, err := pb.NewMessagingServiceClient(f.conn).GetMessage(
				ctx,
				&pb.GetMessageRequest{ConversationId: f.stub.conversation.ID.String(), MessageId: f.stub.message.Message.ID.String()},
			)
			if err != nil {
				t.Fatal(err)
			}

			metrics, err := f.registry.Gather()
			if err != nil || len(metrics) == 0 {
				t.Fatal("request metrics missing")
			}
		})
	}
}
