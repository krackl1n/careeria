package company

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type clientStub struct {
	response *pb.GetCompanyResponse
	err      error
	actor    uuid.UUID
	t        *testing.T
}

func (s clientStub) GetCompany(ctx context.Context, request *pb.GetCompanyRequest, _ ...grpc.CallOption) (*pb.GetCompanyResponse, error) {
	md, _ := metadata.FromOutgoingContext(ctx)
	if values := md.Get("x-principal-sub"); len(values) != 1 || values[0] != s.actor.String() {
		s.t.Fatal("trusted actor was not forwarded")
	}
	return s.response, s.err
}

func TestRequireActive(t *testing.T) {
	for _, tc := range []struct {
		name         string
		code         codes.Code
		lifecycle    pb.CompanyLifecycle
		missing      bool
		inconsistent bool
		want         error
		failure      bool
	}{
		{name: "active", lifecycle: pb.CompanyLifecycle_COMPANY_LIFECYCLE_ACTIVE},
		{name: "blocked", lifecycle: pb.CompanyLifecycle_COMPANY_LIFECYCLE_BLOCKED, want: domain.ErrInvalidTransition, failure: true},
		{name: "absent", code: codes.NotFound, want: domain.ErrNotFound, failure: true},
		{name: "hidden", code: codes.PermissionDenied, want: domain.ErrNotFound, failure: true},
		{name: "dependency down", code: codes.Unavailable, failure: true},
		{name: "empty response", missing: true, failure: true},
		{name: "wrong company", inconsistent: true, failure: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actor, id := uuid.New(), uuid.New()
			response := &pb.GetCompanyResponse{Company: &pb.Company{Id: id.String(), Lifecycle: tc.lifecycle}}
			if tc.missing {
				response = nil
			}
			if tc.inconsistent {
				response.Company.Id = uuid.NewString()
			}
			_, err := New(clientStub{response: response, err: status.Error(tc.code, "private upstream data"), actor: actor, t: t}).ActiveCompanyName(t.Context(), actor, id)
			if (err != nil) != tc.failure || (tc.want != nil && !errors.Is(err, tc.want)) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if err != nil && status.Code(err) != codes.Unknown {
				t.Fatal("raw upstream status leaked")
			}
		})
	}
}

type membershipStub struct{ member *pb.Member }

func (s membershipStub) ListMyMemberships(context.Context, *pb.ListMyMembershipsRequest, ...grpc.CallOption) (*pb.ListMyMembershipsResponse, error) {
	return &pb.ListMyMembershipsResponse{Members: []*pb.Member{s.member}}, nil
}

func TestActiveRoleRequiresMatchingActiveMembershipAndCompany(t *testing.T) {
	actor, id := uuid.New(), uuid.New()
	company := &pb.Company{Id: id.String(), Lifecycle: pb.CompanyLifecycle_COMPANY_LIFECYCLE_ACTIVE, Details: &pb.CompanyDetails{Name: "Company"}}
	row := &pb.Member{CompanyId: id.String(), IdentityId: actor.String(), Role: pb.MemberRole_MEMBER_ROLE_OWNER, Status: pb.MemberStatus_MEMBER_STATUS_ACTIVE}
	m := Membership{Client: membershipStub{row}, Directory: New(clientStub{actor: actor, t: t, response: &pb.GetCompanyResponse{Company: company}})}
	if role, err := m.ActiveRole(t.Context(), actor, id); err != nil || role != "owner" {
		t.Fatal(role, err)
	}
	for _, scope := range [][2]uuid.UUID{{actor, uuid.New()}, {uuid.New(), id}} {
		if _, err := m.ActiveRole(t.Context(), scope[0], scope[1]); !errors.Is(err, domain.ErrPermissionDenied) {
			t.Fatal(err)
		}
	}
	row.Status = pb.MemberStatus_MEMBER_STATUS_SUSPENDED
	if _, err := m.ActiveRole(t.Context(), actor, id); !errors.Is(err, domain.ErrPermissionDenied) {
		t.Fatal(err)
	}
	row.Status = pb.MemberStatus_MEMBER_STATUS_ACTIVE
	company.Lifecycle = pb.CompanyLifecycle_COMPANY_LIFECYCLE_BLOCKED
	if role, err := m.ActiveRole(t.Context(), actor, id); err == nil || role != "" {
		t.Fatal(role, err)
	}
}
