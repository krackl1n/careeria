package openapi

import (
	"strings"
	"testing"

	"buf.build/go/protovalidate"
	policyv1 "github.com/krackl1n/careeria/contracts/gen/authentication/policy/v1"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestCommunicationSendInputValidation(t *testing.T) {
	id := "e16fbd01-c912-42b0-9a7a-f57acf31e334"
	valid := &pb.SendMessageRequest{ConversationId: id, OperationId: id, ExpectedConversationVersion: 1, Content: "Сообщение"}
	for _, tt := range []struct {
		name    string
		change  func(*pb.SendMessageRequest)
		invalid bool
	}{
		{name: "text"},
		{name: "unicode at limit", change: func(r *pb.SendMessageRequest) { r.Content = strings.Repeat("я", 4000) }},
		{name: "above limit", change: func(r *pb.SendMessageRequest) { r.Content = strings.Repeat("я", 4001) }, invalid: true},
		{name: "empty", change: func(r *pb.SendMessageRequest) { r.Content = "" }, invalid: true},
		{name: "attachment only", change: func(r *pb.SendMessageRequest) { r.Content = ""; r.FileIds = []string{id} }},
		{name: "missing operation", change: func(r *pb.SendMessageRequest) { r.OperationId = "" }, invalid: true},
		{name: "invalid conversation", change: func(r *pb.SendMessageRequest) { r.ConversationId = "invalid" }, invalid: true},
		{name: "missing guard", change: func(r *pb.SendMessageRequest) { r.ExpectedConversationVersion = 0 }, invalid: true},
		{name: "duplicate files", change: func(r *pb.SendMessageRequest) { r.FileIds = []string{id, id} }, invalid: true},
		{name: "invalid file", change: func(r *pb.SendMessageRequest) { r.FileIds = []string{"invalid"} }, invalid: true},
		{name: "invalid reply", change: func(r *pb.SendMessageRequest) { r.ReplyToMessageId = proto.String("invalid") }, invalid: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := proto.Clone(valid).(*pb.SendMessageRequest)
			if tt.change != nil {
				tt.change(request)
			}
			err := request.ValidateAll()
			if err == nil {
				err = protovalidate.Validate(request)
			}
			if (err != nil) != tt.invalid {
				t.Fatalf("validation: %v", err)
			}
		})
	}
}

func TestCommunicationEditInputValidation(t *testing.T) {
	id := "e16fbd01-c912-42b0-9a7a-f57acf31e334"
	for _, tt := range []struct {
		name    string
		content *string
		version int64
		invalid bool
	}{
		{"replacement", proto.String("новый текст"), 1, false},
		{"explicit empty replacement", proto.String(""), 1, false},
		{"omitted replacement", nil, 1, true},
		{"missing message version", proto.String("text"), 0, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := &pb.EditMessageRequest{ConversationId: id, MessageId: id, ExpectedConversationVersion: 1, ExpectedMessageVersion: tt.version, Content: tt.content}
			err := request.ValidateAll()
			if err == nil {
				err = protovalidate.Validate(request)
			}
			if (err != nil) != tt.invalid {
				t.Fatalf("validation: %v", err)
			}
		})
	}
}

func TestCommunicationHistoryInputValidation(t *testing.T) {
	id := "e16fbd01-c912-42b0-9a7a-f57acf31e334"
	for _, tt := range []struct {
		name    string
		before  int64
		after   int64
		size    int32
		invalid bool
	}{
		{"latest", 0, 0, 0, false},
		{"older", 20, 0, 100, false},
		{"resume", 0, 20, 20, false},
		{"ambiguous boundaries", 20, 10, 20, true},
		{"negative sequence", -1, 0, 20, true},
		{"unbounded page", 0, 0, 101, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := &pb.ListMessagesRequest{ConversationId: id, BeforeSequence: tt.before, AfterSequence: tt.after, PageSize: tt.size}
			err := request.ValidateAll()
			if err == nil {
				err = protovalidate.Validate(request)
			}
			if (err != nil) != tt.invalid {
				t.Fatalf("validation: %v", err)
			}
		})
	}
}

func TestCommunicationContextInputValidation(t *testing.T) {
	id := "e16fbd01-c912-42b0-9a7a-f57acf31e334"
	for _, tt := range []struct {
		name       string
		kind       pb.ConversationType
		identities []string
		invalid    bool
	}{
		{"application", pb.ConversationType_CONVERSATION_TYPE_APPLICATION, []string{id}, false},
		{"interview", pb.ConversationType_CONVERSATION_TYPE_INTERVIEW, []string{id}, false},
		{"direct is separate", pb.ConversationType_CONVERSATION_TYPE_DIRECT, []string{id}, true},
		{"missing composition", pb.ConversationType_CONVERSATION_TYPE_APPLICATION, nil, true},
		{"duplicate identities", pb.ConversationType_CONVERSATION_TYPE_APPLICATION, []string{id, id}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := &pb.CreateContextConversationRequest{OperationId: id, ContextId: id, Type: tt.kind, ParticipantIdentityIds: tt.identities}
			if err := request.ValidateAll(); (err != nil) != tt.invalid {
				t.Fatalf("validation: %v", err)
			}
		})
	}
}

func TestCommunicationPublicModelsHideBindings(t *testing.T) {
	for _, file := range []protoreflect.FileDescriptor{pb.File_careeria_communication_v1_communication_proto, pb.File_careeria_communication_v1_conversation_service_proto, pb.File_careeria_communication_v1_messaging_service_proto} {
		t.Run(file.Path(), func(t *testing.T) {
			for i := 0; i < file.Messages().Len(); i++ {
				message := file.Messages().Get(i)
				for j := 0; j < message.Fields().Len(); j++ {
					field := message.Fields().Get(j)
					switch field.Name() {
					case "binding_id", "bind_operation_id", "release_operation_id", "request_hash", "storage_object_key":
						t.Errorf("private field: %s", field.FullName())
					case "url":
						if message.Name() != "GetAttachmentDownloadURLResponse" {
							t.Errorf("temporary URL in persisted model: %s", field.FullName())
						}
					}
				}
			}
			for i := 0; i < file.Services().Len(); i++ {
				service := file.Services().Get(i)
				for j := 0; j < service.Methods().Len(); j++ {
					method := service.Methods().Get(j)
					if method.IsStreamingClient() || method.IsStreamingServer() {
						t.Errorf("realtime transport in business service: %s", method.FullName())
					}
					key := "/" + string(service.FullName()) + "/" + string(method.Name())
					if policyv1.MethodAuthenticationPolicies[key] != policyv1.AuthenticationPolicy_AUTHENTICATION_POLICY_REQUIRED {
						t.Errorf("missing authentication policy: %s", key)
					}
				}
			}
		})
	}
}
