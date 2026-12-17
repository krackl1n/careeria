package grpc_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/ctxmeta"
	"github.com/krackl1n/careeria/grpc/interceptor"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/template"
	"github.com/krackl1n/careeria/services/assessment/internal/testutil/grpctest"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/assessmenttemplate"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/sessionexecution"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

type templateStub struct {
	assessmenttemplate.Service
	get func(context.Context, uuid.UUID, uuid.UUID) (*template.Template, error)
}

func (s templateStub) GetTemplate(ctx context.Context, actor, id uuid.UUID) (*template.Template, error) {
	return s.get(ctx, actor, id)
}

type sessionStub struct {
	sessionexecution.Service
}

func TestRPCValidation(t *testing.T) {
	server := grpctest.New(t, templateStub{}, sessionStub{}, nil)
	ctx := grpctest.As(t.Context(), uuid.New())
	id := uuid.NewString()
	cases := []struct {
		method  string
		request proto.Message
	}{
		{pb.AssessmentTemplateService_CreateTemplate_FullMethodName, &pb.CreateTemplateRequest{CompanyId: id, CreateRequestId: id}},
		{pb.AssessmentTemplateService_UpdateTemplate_FullMethodName, &pb.UpdateTemplateRequest{TemplateId: id, Title: "Title"}},
		{pb.AssessmentTemplateService_GetTemplate_FullMethodName, &pb.GetTemplateRequest{TemplateId: "bad"}},
		{pb.AssessmentTemplateService_ListCompanyTemplates_FullMethodName, &pb.ListCompanyTemplatesRequest{CompanyId: id, PageSize: 101}},
		{pb.AssessmentTemplateService_CreateRevision_FullMethodName, &pb.CreateRevisionRequest{TemplateId: id, CreateRequestId: id}},
		{pb.AssessmentTemplateService_UpdateRevision_FullMethodName, &pb.UpdateRevisionRequest{
			TemplateId: id, RevisionId: id, ExpectedVersion: 1, Configuration: &pb.DraftRevisionInput{},
			Tasks: []*pb.AssessmentTaskInput{
				{Id: id, Title: "one", MaxScoreHundredths: 1},
				{Id: uuid.NewString(), Title: "two", MaxScoreHundredths: 1},
			},
		}},
		{pb.AssessmentTemplateService_GetRevision_FullMethodName, &pb.GetRevisionRequest{TemplateId: id}},
		{pb.AssessmentTemplateService_ListRevisions_FullMethodName, &pb.ListRevisionsRequest{TemplateId: id, PageToken: strings.Repeat("x", 2049)}},
		{pb.AssessmentTemplateService_PublishRevision_FullMethodName, &pb.PublishRevisionRequest{TemplateId: id, RevisionId: id}},
		{pb.SessionExecutionService_AssignAssessment_FullMethodName, &pb.AssignAssessmentRequest{
			RevisionId: id, CandidateId: id, ApplicationId: id, CreateRequestId: id,
		}},
		{pb.SessionExecutionService_GetMyAssignedAssessments_FullMethodName, &pb.GetMyAssignedAssessmentsRequest{
			Statuses: []pb.SessionStatus{pb.SessionStatus_SESSION_STATUS_UNSPECIFIED},
		}},
		{pb.SessionExecutionService_StartSession_FullMethodName, &pb.StartSessionRequest{SessionId: id}},
		{pb.SessionExecutionService_GetSessionDetails_FullMethodName, &pb.GetSessionDetailsRequest{SessionId: "bad"}},
		{pb.SessionExecutionService_SubmitTaskSolution_FullMethodName, &pb.SubmitTaskSolutionRequest{
			SessionId: id, TaskId: id, CreateRequestId: id, ExpectedSessionVersion: 1, Language: "go", SourceCode: strings.Repeat("x", 262145),
		}},
		{pb.SessionExecutionService_PollSubmissionResult_FullMethodName, &pb.PollSubmissionResultRequest{SessionId: id}},
		{pb.SessionExecutionService_InitializeLiveCoding_FullMethodName, &pb.InitializeLiveCodingRequest{}},
		{pb.SessionExecutionService_FinalizeSession_FullMethodName, &pb.FinalizeSessionRequest{SessionId: id, ExpectedVersion: -1}},
		{pb.SessionExecutionService_SubmitManualReview_FullMethodName, &pb.SubmitManualReviewRequest{
			SessionId: id, CreateRequestId: id, ExpectedSessionVersion: 1,
			Scores: []*pb.ReviewScoreInput{{CriterionKey: "quality"}, {CriterionKey: "quality"}},
		}},
		{pb.SessionExecutionService_CalculateSessionScore_FullMethodName, &pb.CalculateSessionScoreRequest{SessionId: id}},
		{pb.SessionExecutionService_GetAssessmentReport_FullMethodName, &pb.GetAssessmentReportRequest{SessionId: id, PageSize: 101}},
	}

	registered := server.Server.GRPC().GetServiceInfo()
	if len(registered) != 2 {
		t.Fatalf("registered services=%d", len(registered))
	}

	covered := make(map[string]bool)
	for _, tc := range cases {
		covered[tc.method] = true
		t.Run(tc.method, func(t *testing.T) {
			err := server.Conn.Invoke(t.Context(), tc.method, tc.request, &emptypb.Empty{})
			if status.Code(err) != codes.Unauthenticated {
				t.Fatalf("expected principal check first: %v", err)
			}

			err = server.Conn.Invoke(ctx, tc.method, tc.request, &emptypb.Empty{})
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("invalid request: %v", err)
			}

			for _, detail := range status.Convert(err).Details() {
				if info, ok := detail.(*errdetails.BadRequest); ok && len(info.GetFieldViolations()) > 0 {
					return
				}
			}
			t.Fatalf("missing protobuf validation details: %v", err)
		})
	}

	for service, info := range registered {
		for _, method := range info.Methods {
			if !covered["/"+service+"/"+method.Name] {
				t.Errorf("missing negative test for %s/%s", service, method.Name)
			}
		}
	}
}

func TestRPCPrincipal(t *testing.T) {
	for _, tc := range []struct {
		name   string
		values []string
	}{
		{name: "missing"},
		{name: "malformed", values: []string{"invalid"}},
		{name: "zero", values: []string{uuid.Nil.String()}},
		{name: "multiple", values: []string{uuid.NewString(), uuid.NewString()}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := grpctest.New(t, templateStub{}, sessionStub{}, nil)
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.MD{"x-principal-sub": tc.values})
			_, err := pb.NewAssessmentTemplateServiceClient(f.Conn).GetTemplate(ctx, &pb.GetTemplateRequest{TemplateId: uuid.NewString()})
			if status.Code(err) != codes.Unauthenticated {
				t.Fatalf("invalid forwarded principal: %v", err)
			}
		})
	}
}

type methodTimeout time.Duration

func (m methodTimeout) Timeout(string) time.Duration { return time.Duration(m) }

func TestRPCContext(t *testing.T) {
	for _, tc := range []struct {
		name    string
		timeout time.Duration
		want    codes.Code
	}{
		{name: "request metadata", want: codes.OK},
		{name: "method deadline", timeout: 100 * time.Millisecond, want: codes.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actor, id := uuid.New(), uuid.New()
			stub := templateStub{get: func(ctx context.Context, who, resource uuid.UUID) (*template.Template, error) {
				requestID, _ := ctxmeta.RequestID(ctx)
				correlationID, _ := ctxmeta.CorrelationID(ctx)
				_, deadline := ctx.Deadline()
				if who != actor || resource != id || requestID != "request" || correlationID != "correlation" || deadline != (tc.timeout > 0) {
					return nil, errors.New("wrong request context")
				}
				if deadline {
					<-ctx.Done()
					return nil, ctx.Err()
				}

				return template.New(id, uuid.New(), "Go", time.Now())
			}}
			f := grpctest.New(t, stub, sessionStub{}, &interceptor.MethodTimeoutConfig{Provider: methodTimeout(tc.timeout)})
			ctx := metadata.AppendToOutgoingContext(grpctest.As(t.Context(), actor), "x-request-id", "request", "x-correlation-id", "correlation")
			var headers metadata.MD
			_, err := pb.NewAssessmentTemplateServiceClient(f.Conn).GetTemplate(ctx, &pb.GetTemplateRequest{TemplateId: id.String()}, grpc.Header(&headers))
			if status.Code(err) != tc.want {
				t.Fatalf("unexpected result: %v", err)
			}

			if values := headers.Get("x-request-id"); len(values) != 1 || values[0] != "request" {
				t.Fatalf("missing request ID: %v", headers)
			}

			metrics, err := f.Registry.Gather()
			if err != nil || len(metrics) == 0 {
				t.Fatal("request metrics missing")
			}
		})
	}
}

func TestRPCApplicationErrors(t *testing.T) {
	for _, tc := range []struct {
		kind apperr.Kind
		want codes.Code
	}{
		{apperr.InvalidArgument, codes.InvalidArgument},
		{apperr.Unauthorized, codes.Unauthenticated},
		{apperr.Forbidden, codes.PermissionDenied},
		{apperr.NotFound, codes.NotFound},
		{apperr.AlreadyExists, codes.AlreadyExists},
		{apperr.Aborted, codes.Aborted},
		{apperr.FailedPrecondition, codes.FailedPrecondition},
		{apperr.Unavailable, codes.Unavailable},
		{apperr.Internal, codes.Internal},
		{apperr.Canceled, codes.Canceled},
		{apperr.DeadlineExceeded, codes.DeadlineExceeded},
	} {
		t.Run(string(tc.kind), func(t *testing.T) {
			stub := templateStub{get: func(context.Context, uuid.UUID, uuid.UUID) (*template.Template, error) {
				err := apperr.New(tc.kind, "assessment_reason", "public message", errors.New("private storage details"))
				return nil, fmt.Errorf("private operation: %w", err)
			}}
			f := grpctest.New(t, stub, sessionStub{}, nil)
			ctx := grpctest.As(t.Context(), uuid.New())
			_, err := pb.NewAssessmentTemplateServiceClient(f.Conn).GetTemplate(ctx, &pb.GetTemplateRequest{TemplateId: uuid.NewString()})
			if status.Code(err) != tc.want || strings.Contains(err.Error(), "private") {
				t.Fatalf("unsafe or unexpected error: %v", err)
			}

			for _, detail := range status.Convert(err).Details() {
				if info, ok := detail.(*errdetails.ErrorInfo); ok && info.GetDomain() == "careeria.assessment" && info.GetReason() == "assessment_reason" {
					return
				}
			}
			t.Fatalf("lost error reason: %v", err)
		})
	}
}

func TestRPCRecovery(t *testing.T) {
	for _, tc := range []struct {
		name   string
		panics bool
		err    error
	}{
		{name: "missing response"},
		{name: "unexpected service error", err: errors.New("private data")},
		{name: "panic", panics: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stub := templateStub{get: func(context.Context, uuid.UUID, uuid.UUID) (*template.Template, error) {
				if tc.panics {
					panic("private data")
				}

				return nil, tc.err
			}}
			f := grpctest.New(t, stub, sessionStub{}, nil)
			ctx := grpctest.As(t.Context(), uuid.New())
			_, err := pb.NewAssessmentTemplateServiceClient(f.Conn).GetTemplate(ctx, &pb.GetTemplateRequest{TemplateId: uuid.NewString()})
			if status.Code(err) != codes.Internal || strings.Contains(err.Error(), "private") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
