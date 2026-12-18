package openapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	openapiv2 "github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2/options"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	policyv1 "github.com/krackl1n/careeria/contracts/gen/authentication/policy/v1"
	assessmentv1 "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	candidatev1 "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	communicationv1 "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	companyv1 "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	filev1 "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	hiringv1 "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	notificationv1 "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	vacancyv1 "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	annotations "google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

var pathField = regexp.MustCompile(`\{([a-z_]+)\}`)

func businessMethods() []protoreflect.MethodDescriptor {
	files := []protoreflect.FileDescriptor{
		assessmentv1.File_careeria_assessment_v1_assessment_template_service_proto,
		assessmentv1.File_careeria_assessment_v1_session_execution_service_proto,
		communicationv1.File_careeria_communication_v1_conversation_service_proto,
		communicationv1.File_careeria_communication_v1_messaging_service_proto,
		filev1.File_careeria_file_v1_file_upload_service_proto,
		filev1.File_careeria_file_v1_file_binding_service_proto,
		notificationv1.File_careeria_notification_v1_notification_service_proto,
		companyv1.File_careeria_company_v1_company_service_proto,
		companyv1.File_careeria_company_v1_membership_service_proto,
		candidatev1.File_careeria_candidate_v1_candidate_profile_service_proto,
		candidatev1.File_careeria_candidate_v1_candidate_query_service_proto,
		candidatev1.File_careeria_candidate_v1_resume_service_proto,
		vacancyv1.File_careeria_vacancy_v1_vacancy_service_proto,
		vacancyv1.File_careeria_vacancy_v1_vacancy_query_service_proto,
		hiringv1.File_careeria_hiring_v1_application_service_proto,
		hiringv1.File_careeria_hiring_v1_interview_service_proto,
		hiringv1.File_careeria_hiring_v1_offer_service_proto,
	}
	var methods []protoreflect.MethodDescriptor
	for _, file := range files {
		for i := 0; i < file.Services().Len(); i++ {
			service := file.Services().Get(i)
			for j := 0; j < service.Methods().Len(); j++ {
				methods = append(methods, service.Methods().Get(j))
			}
		}
	}
	return methods
}

func httpBinding(t *testing.T, method protoreflect.MethodDescriptor) (string, string, string) {
	t.Helper()
	if !proto.HasExtension(method.Options(), annotations.E_Http) {
		t.Fatalf("%s has no HTTP binding", method.FullName())
	}
	rule := proto.GetExtension(method.Options(), annotations.E_Http).(*annotations.HttpRule)
	switch pattern := rule.GetPattern().(type) {
	case *annotations.HttpRule_Get:
		return http.MethodGet, pattern.Get, rule.GetBody()
	case *annotations.HttpRule_Post:
		return http.MethodPost, pattern.Post, rule.GetBody()
	case *annotations.HttpRule_Put:
		return http.MethodPut, pattern.Put, rule.GetBody()
	case *annotations.HttpRule_Patch:
		return http.MethodPatch, pattern.Patch, rule.GetBody()
	case *annotations.HttpRule_Delete:
		return http.MethodDelete, pattern.Delete, rule.GetBody()
	default:
		t.Fatalf("unsupported HTTP binding for %s", method.FullName())
		return "", "", ""
	}
}

func TestBusinessRPCAnnotationsAndSwagger(t *testing.T) {
	var specification map[string]any
	if err := json.Unmarshal(Specification(), &specification); err != nil {
		t.Fatal(err)
	}
	if !stringSet(specification["schemes"])["https"] {
		t.Fatal("Swagger must support HTTPS")
	}
	paths := mustObject(t, specification, "paths")
	operationIDs := map[string]bool{}
	for _, method := range businessMethods() {
		t.Run(string(method.FullName()), func(t *testing.T) {
			options := method.Options()
			if !proto.HasExtension(options, policyv1.E_Authentication) {
				t.Fatal("authentication policy is missing")
			}
			policy := proto.GetExtension(options, policyv1.E_Authentication).(policyv1.AuthenticationPolicy)
			if policy == policyv1.AuthenticationPolicy_AUTHENTICATION_POLICY_UNSPECIFIED {
				t.Fatal("authentication policy is unspecified")
			}
			if !proto.HasExtension(options, openapiv2.E_Openapiv2Operation) {
				t.Fatal("OpenAPI operation is missing")
			}
			operation := proto.GetExtension(options, openapiv2.E_Openapiv2Operation).(*openapiv2.Operation)
			if operation.GetSummary() == "" || len(operation.GetTags()) == 0 || operation.GetDescription() == "" {
				t.Fatal("OpenAPI tags, summary and description are required")
			}
			if strings.TrimSuffix(operation.GetSummary(), ".") == strings.TrimSuffix(operation.GetDescription(), ".") {
				t.Fatal("description must explain operation behavior")
			}
			if operation.GetOperationId() == "" || operationIDs[operation.GetOperationId()] {
				t.Fatalf("missing or duplicate operationId: %q", operation.GetOperationId())
			}
			operationIDs[operation.GetOperationId()] = true
			verb, path, body := httpBinding(t, method)
			if verb == http.MethodGet || verb == http.MethodDelete {
				if body != "" {
					t.Fatal("GET and DELETE parameters must use path and query")
				}
			} else if body != "*" {
				t.Fatal("write operations must bind their JSON request body")
			}
			swaggerPath := pathField.ReplaceAllStringFunc(path, func(variable string) string {
				field := method.Input().Fields().ByName(protoreflect.Name(strings.Trim(variable, "{}")))
				if field == nil {
					t.Fatalf("unknown path field: %s", variable)
				}
				return "{" + field.JSONName() + "}"
			})
			generated := mustObject(t, mustObject(t, paths, swaggerPath), strings.ToLower(verb))
			if generated["operationId"] != operation.GetOperationId() || generated["description"] != operation.GetDescription() {
				t.Fatal("Swagger diverged from protobuf operation options")
			}
		})
	}
	for name, raw := range mustObject(t, specification, "definitions") {
		schema := raw.(map[string]any)
		properties, _ := schema["properties"].(map[string]any)
		for field := range stringSet(schema["required"]) {
			if _, present := properties[field]; !present {
				t.Errorf("%s requires a field absent from its HTTP schema: %s", name, field)
			}
		}
	}
}

type rpcInvocation struct {
	method  string
	request proto.Message
}

type recordingConnection struct {
	calls chan rpcInvocation
}

func (c *recordingConnection) Invoke(_ context.Context, method string, request, _ any, _ ...grpc.CallOption) error {
	c.calls <- rpcInvocation{method: method, request: proto.Clone(request.(proto.Message))}
	return nil
}

func (c *recordingConnection) NewStream(ctx context.Context, _ *grpc.StreamDesc, method string, _ ...grpc.CallOption) (grpc.ClientStream, error) {
	return &recordingStream{connection: c, ctx: ctx, method: method}, nil
}

type recordingStream struct {
	connection *recordingConnection
	ctx        context.Context
	method     string
	received   bool
}

func (s *recordingStream) Header() (metadata.MD, error) { return nil, nil }
func (s *recordingStream) Trailer() metadata.MD         { return nil }
func (s *recordingStream) CloseSend() error             { return nil }
func (s *recordingStream) Context() context.Context     { return s.ctx }
func (s *recordingStream) SendMsg(message any) error {
	s.connection.calls <- rpcInvocation{method: s.method, request: proto.Clone(message.(proto.Message))}
	return nil
}
func (s *recordingStream) RecvMsg(message any) error {
	if s.received {
		return io.EOF
	}
	s.received = true
	proto.Merge(message.(proto.Message), &notificationv1.ConnectStreamResponse{Kind: notificationv1.InboxSignalKind_INBOX_SIGNAL_KIND_READY})
	return nil
}

func scalarValue(field protoreflect.FieldDescriptor) (protoreflect.Value, string, bool) {
	if field.IsList() || field.IsMap() {
		return protoreflect.Value{}, "", false
	}
	switch field.Kind() {
	case protoreflect.StringKind:
		value := "contract-check"
		if strings.HasSuffix(string(field.Name()), "_id") {
			value = "f463f9e8-3b55-46de-a550-40961b1995d2"
		}
		return protoreflect.ValueOfString(value), value, true
	case protoreflect.Int64Kind:
		return protoreflect.ValueOfInt64(7), "7", true
	case protoreflect.Int32Kind:
		return protoreflect.ValueOfInt32(2), "2", true
	case protoreflect.BoolKind:
		return protoreflect.ValueOfBool(true), "true", true
	case protoreflect.EnumKind:
		value := field.Enum().Values().Get(1)
		return protoreflect.ValueOfEnum(value.Number()), string(value.Name()), true
	default:
		return protoreflect.Value{}, "", false
	}
}

func TestAllBusinessHTTPBindingsOverHTTPS(t *testing.T) {
	connection := &recordingConnection{calls: make(chan rpcInvocation, 1)}
	mux := runtime.NewServeMux()
	ctx := context.Background()
	registrations := []func() error{
		func() error {
			return assessmentv1.RegisterAssessmentTemplateServiceHandlerClient(ctx, mux, assessmentv1.NewAssessmentTemplateServiceClient(connection))
		},
		func() error {
			return assessmentv1.RegisterSessionExecutionServiceHandlerClient(ctx, mux, assessmentv1.NewSessionExecutionServiceClient(connection))
		},
		func() error {
			return communicationv1.RegisterConversationServiceHandlerClient(ctx, mux, communicationv1.NewConversationServiceClient(connection))
		},
		func() error {
			return communicationv1.RegisterMessagingServiceHandlerClient(ctx, mux, communicationv1.NewMessagingServiceClient(connection))
		},
		func() error {
			return filev1.RegisterFileUploadServiceHandlerClient(ctx, mux, filev1.NewFileUploadServiceClient(connection))
		},
		func() error {
			return filev1.RegisterFileBindingServiceHandlerClient(ctx, mux, filev1.NewFileBindingServiceClient(connection))
		},
		func() error {
			return notificationv1.RegisterNotificationServiceHandlerClient(ctx, mux, notificationv1.NewNotificationServiceClient(connection))
		},
		func() error {
			return companyv1.RegisterCompanyServiceHandlerClient(ctx, mux, companyv1.NewCompanyServiceClient(connection))
		},
		func() error {
			return companyv1.RegisterMembershipServiceHandlerClient(ctx, mux, companyv1.NewMembershipServiceClient(connection))
		},
		func() error {
			return hiringv1.RegisterApplicationServiceHandlerClient(ctx, mux, hiringv1.NewApplicationServiceClient(connection))
		},
		func() error {
			return hiringv1.RegisterInterviewServiceHandlerClient(ctx, mux, hiringv1.NewInterviewServiceClient(connection))
		},
		func() error {
			return hiringv1.RegisterOfferServiceHandlerClient(ctx, mux, hiringv1.NewOfferServiceClient(connection))
		},
		func() error {
			return candidatev1.RegisterCandidateProfileServiceHandlerClient(ctx, mux, candidatev1.NewCandidateProfileServiceClient(connection))
		},
		func() error {
			return candidatev1.RegisterCandidateQueryServiceHandlerClient(ctx, mux, candidatev1.NewCandidateQueryServiceClient(connection))
		},
		func() error {
			return candidatev1.RegisterResumeServiceHandlerClient(ctx, mux, candidatev1.NewResumeServiceClient(connection))
		},
		func() error {
			return vacancyv1.RegisterVacancyServiceHandlerClient(ctx, mux, vacancyv1.NewVacancyServiceClient(connection))
		},
		func() error {
			return vacancyv1.RegisterVacancyQueryServiceHandlerClient(ctx, mux, vacancyv1.NewVacancyQueryServiceClient(connection))
		},
	}
	for _, register := range registrations {
		if err := register(); err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewTLSServer(mux)
	defer server.Close()
	for _, method := range businessMethods() {
		t.Run(string(method.FullName()), func(t *testing.T) {
			verb, path, bodyBinding := httpBinding(t, method)
			expected := dynamicpb.NewMessage(method.Input())
			body := dynamicpb.NewMessage(method.Input())
			pathFields := map[protoreflect.Name]bool{}
			path = pathField.ReplaceAllStringFunc(path, func(variable string) string {
				name := protoreflect.Name(strings.Trim(variable, "{}"))
				field := method.Input().Fields().ByName(name)
				value, encoded, ok := scalarValue(field)
				if !ok {
					t.Fatalf("unsupported path field: %s", name)
				}
				pathFields[name] = true
				expected.Set(field, value)
				return url.PathEscape(encoded)
			})
			query := url.Values{}
			for i := 0; i < method.Input().Fields().Len(); i++ {
				field := method.Input().Fields().Get(i)
				if pathFields[field.Name()] {
					continue
				}
				// Unlike a protobuf message, url.Values does not enforce oneof.
				if group := field.ContainingOneof(); group != nil && expected.WhichOneof(group) != nil {
					continue
				}
				value, encoded, ok := scalarValue(field)
				if !ok {
					continue
				}
				expected.Set(field, value)
				if bodyBinding == "*" {
					body.Set(field, value)
				} else {
					query.Set(field.JSONName(), encoded)
				}
			}
			var payload []byte
			if bodyBinding == "*" {
				var err error
				payload, err = protojson.Marshal(body)
				if err != nil {
					t.Fatal(err)
				}
			}
			request, err := http.NewRequest(verb, server.URL+path+"?"+query.Encode(), bytes.NewReader(payload))
			if err != nil {
				t.Fatal(err)
			}
			request.Header.Set("Content-Type", "application/json")
			response, err := server.Client().Do(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != http.StatusOK {
				data, _ := io.ReadAll(response.Body)
				t.Fatalf("HTTPS transcoding failed (%d): %s", response.StatusCode, data)
			}
			select {
			case invocation := <-connection.calls:
				fullMethod := "/" + string(method.Parent().FullName()) + "/" + string(method.Name())
				if invocation.method != fullMethod || !proto.Equal(expected, invocation.request) {
					t.Fatalf("wrong gRPC mapping for %s: %s %v", fullMethod, invocation.method, invocation.request)
				}
			default:
				t.Fatal("HTTPS request did not reach its gRPC method")
			}
		})
	}
}

func TestListApplicationsQueryScope(t *testing.T) {
	connection := &recordingConnection{calls: make(chan rpcInvocation, 1)}
	mux := runtime.NewServeMux()
	if err := hiringv1.RegisterApplicationServiceHandlerClient(t.Context(), mux, hiringv1.NewApplicationServiceClient(connection)); err != nil {
		t.Fatal(err)
	}
	const id = "f463f9e8-3b55-46de-a550-40961b1995d2"
	for _, tc := range []struct {
		name, query string
		want        *hiringv1.ListApplicationsRequest
	}{
		{"candidate", "candidateId=" + id, &hiringv1.ListApplicationsRequest{Scope: &hiringv1.ListApplicationsRequest_CandidateId{CandidateId: id}}},
		{"vacancy", "vacancyId=" + id, &hiringv1.ListApplicationsRequest{Scope: &hiringv1.ListApplicationsRequest_VacancyId{VacancyId: id}}},
		{"conflicting filters", "candidateId=" + id + "&vacancyId=" + id, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/hiring/applications?"+tc.query, nil))
			if tc.want == nil {
				if rec.Code != http.StatusBadRequest || len(connection.calls) != 0 {
					t.Fatalf("expected conflicting filters to be rejected before gRPC, got %d", rec.Code)
				}
				return
			}
			if rec.Code != http.StatusOK || len(connection.calls) != 1 {
				t.Fatalf("expected one gRPC call, got HTTP %d: %s", rec.Code, rec.Body)
			}
			if got := (<-connection.calls).request; !proto.Equal(got, tc.want) {
				t.Fatalf("scope: got %v, want %v", got, tc.want)
			}
		})
	}
}
