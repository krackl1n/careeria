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
			err := New(clientStub{response: response, err: status.Error(tc.code, "private upstream data"), actor: actor, t: t}).RequireActive(t.Context(), actor, id)
			if (err != nil) != tc.failure || (tc.want != nil && !errors.Is(err, tc.want)) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if err != nil && status.Code(err) != codes.Unknown {
				t.Fatal("raw upstream status leaked")
			}
		})
	}
}
