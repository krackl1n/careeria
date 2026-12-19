package membership

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
)

type Service interface {
	ListMyMemberships(context.Context, uuid.UUID) ([]*member.Member, error)
	InviteMember(
		ctx context.Context,
		actorID, companyID, requestID, inviteeID uuid.UUID,
		expectedCompany int64,
		proposedRole role.Role,
		expiresAt time.Time,
	) (*invitation.Invitation, int64, error)
	GetInvitation(ctx context.Context, actorID, companyID, invitationID uuid.UUID) (*invitation.Invitation, int64, error)
	RevokeInvitation(
		ctx context.Context,
		actorID, companyID, invitationID uuid.UUID,
		expectedCompany, expectedInvitation int64,
	) (*invitation.Invitation, int64, error)
	AcceptInvitation(
		ctx context.Context,
		actorID, companyID, invitationID uuid.UUID,
		expectedCompany, expectedInvitation int64,
	) (*invitation.Invitation, *member.Member, int64, error)
	ChangeRole(
		ctx context.Context,
		actorID, companyID, memberID uuid.UUID,
		expectedCompany, expectedMember int64,
		nextRole role.Role,
	) (*member.Member, int64, error)
	GrantOwnership(ctx context.Context, actorID, companyID, memberID uuid.UUID, expectedCompany, expectedMember int64) (*member.Member, int64, error)
	SuspendMember(
		ctx context.Context,
		actorID, companyID, memberID uuid.UUID,
		expectedCompany, expectedMember int64,
		reason string,
	) (*member.Member, int64, error)
	RestoreMember(ctx context.Context, actorID, companyID, memberID uuid.UUID, expectedCompany, expectedMember int64) (*member.Member, int64, error)
	RemoveMember(
		ctx context.Context,
		actorID, companyID, memberID uuid.UUID,
		expectedCompany, expectedMember int64,
		reason string,
	) (*member.Member, int64, error)
	LeaveCompany(
		ctx context.Context,
		actorID, companyID uuid.UUID,
		expectedCompany, expectedMember int64,
		reason string,
	) (*member.Member, int64, error)
	ListMembers(
		ctx context.Context,
		actorID, companyID uuid.UUID,
		statuses []member.Status,
		limit int,
		cursor *readmodel.Cursor,
	) (readmodel.MemberPage, int64, error)
	ListInvitations(
		ctx context.Context,
		actorID, companyID uuid.UUID,
		statuses []invitation.Status,
		limit int,
		cursor *readmodel.Cursor,
	) (readmodel.InvitationPage, int64, error)
}

type NameDirectory interface {
	DisplayNames(context.Context, []string) (map[string]string, error)
}
type Handler struct {
	Names NameDirectory
	pb.UnimplementedMembershipServiceServer
	service Service
}

func NewHandler(service Service) (*Handler, error) {
	if service == nil {
		return nil, errors.New("membership service is required")
	}

	return &Handler{service: service}, nil
}
