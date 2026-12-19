package company

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Client interface {
	GetCompany(context.Context, *pb.GetCompanyRequest, ...grpc.CallOption) (*pb.GetCompanyResponse, error)
}

type Directory struct{ client Client }

func New(client Client) *Directory { return &Directory{client: client} }

func (d *Directory) ActiveCompanyName(ctx context.Context, actor, company uuid.UUID) (string, error) {
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", actor.String()))
	result, err := d.client.GetCompany(ctx, &pb.GetCompanyRequest{CompanyId: company.String()})
	if err != nil {
		switch status.Code(err) {
		case codes.NotFound, codes.PermissionDenied:
			return "", fmt.Errorf("read related company: %w", domain.ErrNotFound)
		case codes.FailedPrecondition:
			return "", fmt.Errorf("company is not active: %w", domain.ErrInvalidTransition)
		case codes.Canceled:
			return "", context.Canceled
		case codes.DeadlineExceeded:
			return "", context.DeadlineExceeded
		default:
			return "", fmt.Errorf("company dependency failed (%s)", status.Code(err))
		}
	}
	if result == nil || result.Company == nil || result.Company.Id != company.String() {
		return "", fmt.Errorf("company returned inconsistent data")
	}
	if result.Company.Lifecycle != pb.CompanyLifecycle_COMPANY_LIFECYCLE_ACTIVE {
		return "", fmt.Errorf("company cannot own new vacancy: %w", domain.ErrInvalidTransition)
	}
	return result.Company.GetDetails().GetName(), nil
}

type Membership struct {
	Directory *Directory
	Client    interface {
		ListMyMemberships(context.Context, *pb.ListMyMembershipsRequest, ...grpc.CallOption) (*pb.ListMyMembershipsResponse, error)
	}
}

func (m Membership) ActiveRole(ctx context.Context, actor, company uuid.UUID) (string, error) {
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", actor.String()))
	result, err := m.Client.ListMyMemberships(ctx, &pb.ListMyMembershipsRequest{})
	if err != nil {
		return "", fmt.Errorf("read active memberships: %w", err)
	}
	for _, row := range result.GetMembers() {
		if row.GetCompanyId() != company.String() || row.GetIdentityId() != actor.String() || row.GetStatus() != pb.MemberStatus_MEMBER_STATUS_ACTIVE {
			continue
		}
		if _, err = m.Directory.ActiveCompanyName(ctx, actor, company); err != nil {
			return "", err
		}
		switch row.GetRole() {
		case pb.MemberRole_MEMBER_ROLE_OWNER:
			return "owner", nil
		case pb.MemberRole_MEMBER_ROLE_RECRUITER:
			return "recruiter", nil
		default:
			return "", nil
		}
	}
	return "", domain.ErrPermissionDenied
}
