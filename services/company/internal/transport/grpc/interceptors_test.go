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

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/grpc/interceptor"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func TestRPCPrincipal(t *testing.T) {
	for _, tc := range []struct {
		name   string
		values []string
		want   codes.Code
	}{
		{name: "missing principal", want: codes.Unauthenticated},
		{name: "malformed identity", values: []string{"invalid"}, want: codes.Unauthenticated},
		{name: "zero identity", values: []string{uuid.Nil.String()}, want: codes.Unauthenticated},
		{
			name:   "multiple identities",
			values: []string{uuid.NewString(), uuid.NewString()},
			want:   codes.Unauthenticated,
		},
		{name: "trusted identity", values: []string{uuid.NewString()}, want: codes.OK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.MD{"x-principal-sub": tc.values})
			_, err := pb.NewCompanyServiceClient(f.conn).GetCompany(ctx, &pb.GetCompanyRequest{CompanyId: f.stub.companyValue.Company.ID.String()})
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want %s", err, tc.want)
			}
			if tc.want == codes.OK {
				call := <-f.stub.calls
				if call.Actor.String() != tc.values[0] {
					t.Fatalf("actor=%s", call.Actor)
				}
			} else if len(f.stub.calls) != 0 {
				t.Fatal("unauthenticated call reached service")
			}
		})
	}
}

func TestRPCValidationConstraints(t *testing.T) {
	for _, tc := range []struct {
		name    string
		method  string
		request func(*rpcFixture) proto.Message
		output  func() proto.Message
	}{
		{name: "owner invitation prohibited", method: pb.MembershipService_InviteMember_FullMethodName, request: func(f *rpcFixture) proto.Message {
			return &pb.InviteMemberRequest{
				CompanyId:              f.stub.companyValue.Company.ID.String(),
				ExpectedCompanyVersion: 1,
				CreateRequestId:        uuid.NewString(),
				InviteeIdentityId:      uuid.NewString(),
				ProposedRole:           pb.MemberRole_MEMBER_ROLE_OWNER,
				ExpiresAt:              f.invitationProto.ExpiresAt,
			}
		}, output: func() proto.Message { return &pb.InviteMemberResponse{} }},
		{name: "duplicate filters", method: pb.MembershipService_ListMembers_FullMethodName, request: func(f *rpcFixture) proto.Message {
			return &pb.ListMembersRequest{
				CompanyId: f.stub.companyValue.Company.ID.String(),
				Statuses:  []pb.MemberStatus{pb.MemberStatus_MEMBER_STATUS_ACTIVE, pb.MemberStatus_MEMBER_STATUS_ACTIVE},
				PageSize:  2,
			}
		}, output: func() proto.Message { return &pb.ListMembersResponse{} }},
		{name: "oversized page", method: pb.MembershipService_ListMembers_FullMethodName, request: func(f *rpcFixture) proto.Message {
			return &pb.ListMembersRequest{
				CompanyId: f.stub.companyValue.Company.ID.String(),
				Statuses:  []pb.MemberStatus{pb.MemberStatus_MEMBER_STATUS_ACTIVE},
				PageSize:  101,
			}
		}, output: func() proto.Message { return &pb.ListMembersResponse{} }},
		{name: "blank company name", method: pb.CompanyService_CreateCompany_FullMethodName, request: func(*rpcFixture) proto.Message {
			return &pb.CreateCompanyRequest{CreateRequestId: uuid.NewString(), Details: &pb.CompanyDetailsInput{Name: "   "}}
		}, output: func() proto.Message { return &pb.CreateCompanyResponse{} }},
		{name: "invalid website", method: pb.CompanyService_CreateCompany_FullMethodName, request: func(*rpcFixture) proto.Message {
			return &pb.CreateCompanyRequest{
				CreateRequestId: uuid.NewString(),
				Details:         &pb.CompanyDetailsInput{Name: "Acme", WebsiteUrl: "file:///private"},
			}
		}, output: func() proto.Message { return &pb.CreateCompanyResponse{} }},
		{
			name:    "invalid identity",
			method:  pb.CompanyService_GetCompany_FullMethodName,
			request: func(*rpcFixture) proto.Message { return &pb.GetCompanyRequest{CompanyId: "bad"} },
			output:  func() proto.Message { return &pb.GetCompanyResponse{} },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			err := f.conn.Invoke(ctx, tc.method, tc.request(f), tc.output())
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("error=%v", err)
			}
			if len(f.stub.calls) != 0 {
				t.Fatal("invalid request reached service")
			}
			details := status.Convert(err).Details()
			found := false
			for _, detail := range details {
				if _, ok := detail.(*errdetails.BadRequest); ok {
					found = true
				}
			}
			if !found {
				t.Fatal("field violation details were lost")
			}
		})
	}
}

func TestRPCApplicationErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		kind apperr.Kind
		code codes.Code
	}{
		{name: "invalid input", kind: apperr.InvalidArgument, code: codes.InvalidArgument},
		{name: "unauthorized", kind: apperr.Unauthorized, code: codes.Unauthenticated},
		{name: "forbidden", kind: apperr.Forbidden, code: codes.PermissionDenied},
		{name: "not found", kind: apperr.NotFound, code: codes.NotFound},
		{name: "duplicate", kind: apperr.AlreadyExists, code: codes.AlreadyExists},
		{name: "version conflict", kind: apperr.Aborted, code: codes.Aborted},
		{name: "invalid lifecycle", kind: apperr.FailedPrecondition, code: codes.FailedPrecondition},
		{name: "unavailable", kind: apperr.Unavailable, code: codes.Unavailable},
		{name: "internal", kind: apperr.Internal, code: codes.Internal},
		{name: "canceled", kind: apperr.Canceled, code: codes.Canceled},
		{name: "deadline", kind: apperr.DeadlineExceeded, code: codes.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, func(s *businessStub) {
				s.resultError = fmt.Errorf(
					"service call: %w",
					apperr.New(tc.kind, "company_test_reason", "public message", errors.New("private storage detail")),
				)
			}, nil)
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			_, err := pb.NewCompanyServiceClient(f.conn).GetCompany(ctx, &pb.GetCompanyRequest{CompanyId: f.stub.companyValue.Company.ID.String()})
			if status.Code(err) != tc.code {
				t.Fatalf("error=%v, want %s", err, tc.code)
			}
			if strings.Contains(err.Error(), "private storage detail") || strings.Contains(err.Error(), "service call") {
				t.Fatal("private cause leaked to client")
			}
			found := false
			for _, detail := range status.Convert(err).Details() {
				if info, ok := detail.(*errdetails.ErrorInfo); ok && info.Reason == "company_test_reason" && info.Domain == "careeria.company" {
					found = true
				}
			}
			if !found {
				t.Fatal("application error reason or domain lost")
			}
		})
	}
}

func TestRPCRecovery(t *testing.T) {
	for _, tc := range []struct {
		name        string
		handle      func(context.Context) error
		nilResource bool
	}{
		{name: "panic recovered", handle: func(context.Context) error { panic("private panic detail") }},
		{
			name:   "unexpected error hidden",
			handle: func(context.Context) error { return errors.New("private storage detail") },
		},
		{name: "missing domain response", nilResource: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, func(s *businessStub) {
				s.handle = tc.handle
				if tc.nilResource {
					s.companyValue.Company = nil
				}
			}, nil)
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			_, err := pb.NewCompanyServiceClient(f.conn).GetCompany(ctx, &pb.GetCompanyRequest{CompanyId: uuid.NewString()})
			if status.Code(err) != codes.Internal || strings.Contains(err.Error(), "private") {
				t.Fatalf("error=%v", err)
			}
		})
	}
}

type methodTimeout struct{ value time.Duration }

func (t methodTimeout) Timeout(string) time.Duration { return t.value }

func TestRPCMethodTimeout(t *testing.T) {
	for _, tc := range []struct {
		name     string
		duration time.Duration
		wait     bool
		want     codes.Code
	}{
		{
			name:     "deadline propagated",
			duration: 30 * time.Millisecond,
			wait:     true,
			want:     codes.DeadlineExceeded,
		},
		{name: "timeout disabled", want: codes.OK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			observed := make(chan bool, 1)
			f := newRPCFixture(t, func(s *businessStub) {
				s.handle = func(ctx context.Context) error {
					_, ok := ctx.Deadline()
					observed <- ok
					if tc.wait {
						<-ctx.Done()
						return ctx.Err()
					}
					return nil
				}
			}, &interceptor.MethodTimeoutConfig{Provider: methodTimeout{value: tc.duration}})
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			_, err := pb.NewCompanyServiceClient(f.conn).GetCompany(ctx, &pb.GetCompanyRequest{CompanyId: f.stub.companyValue.Company.ID.String()})
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v", err)
			}
			if deadline := <-observed; deadline != tc.wait {
				t.Fatalf("deadline present=%v", deadline)
			}
		})
	}
}

func TestRPCServerRegistersServices(t *testing.T) {
	for _, name := range []string{pb.CompanyService_ServiceDesc.ServiceName, pb.MembershipService_ServiceDesc.ServiceName} {
		t.Run(name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			services := f.server.GRPC().GetServiceInfo()
			if len(services) != 2 {
				t.Fatalf("unexpected services: %v", services)
			}
			if _, ok := services[name]; !ok {
				t.Fatalf("service %s missing", name)
			}
		})
	}
}
