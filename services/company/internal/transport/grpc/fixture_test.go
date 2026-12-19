package grpc

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/ctxmeta"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/domain/registration"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
	companyhandler "github.com/krackl1n/careeria/services/company/internal/transport/grpc/company"
	membershiphandler "github.com/krackl1n/careeria/services/company/internal/transport/grpc/membership"
)

type invocation struct {
	Method        string
	Actor         uuid.UUID
	Attributes    []any
	RequestID     string
	CorrelationID string
}

type businessStub struct {
	calls             chan invocation
	resultError       error
	handle            func(context.Context) error
	companyValue      readmodel.Company
	memberValue       *member.Member
	invitationValue   *invitation.Invitation
	verificationValue *verification.Request
	memberPage        readmodel.MemberPage
	invitationPage    readmodel.InvitationPage
	verificationPage  readmodel.VerificationPage
	version           int64
}

func (s *businessStub) record(ctx context.Context, name string, actor uuid.UUID, attributes ...any) error {
	requestID, _ := ctxmeta.RequestID(ctx)
	correlationID, _ := ctxmeta.CorrelationID(ctx)
	s.calls <- invocation{
		Method:        name,
		Actor:         actor,
		Attributes:    attributes,
		RequestID:     requestID,
		CorrelationID: correlationID,
	}

	if s.handle != nil {
		return s.handle(ctx)
	}

	return s.resultError
}

func (s *businessStub) CreateCompany(ctx context.Context, actorID, requestID uuid.UUID, profile company.Profile) (readmodel.Company, *member.Member, error) {
	if err := s.record(ctx, "CreateCompany", actorID, requestID, profile); err != nil {
		return readmodel.Company{}, nil, err
	}

	return s.companyValue, s.memberValue, nil
}

func (s *businessStub) GetCompany(ctx context.Context, actorID, companyID uuid.UUID) (readmodel.Company, error) {
	if err := s.record(ctx, "GetCompany", actorID, companyID); err != nil {
		return readmodel.Company{}, err
	}

	return s.companyValue, nil
}

func (s *businessStub) UpdateCompany(ctx context.Context, actorID, companyID uuid.UUID, expectedCompany int64, profile company.Profile) (readmodel.Company, error) {
	if err := s.record(ctx, "UpdateCompany", actorID, companyID, expectedCompany, profile); err != nil {
		return readmodel.Company{}, err
	}

	return s.companyValue, nil
}

func (s *businessStub) SubmitVerification(ctx context.Context, actorID, companyID, requestID uuid.UUID, expectedCompany int64) (*verification.Request, int64, error) {
	if err := s.record(ctx, "SubmitVerification", actorID, companyID, requestID, expectedCompany); err != nil {
		return nil, 0, err
	}

	return s.verificationValue, s.version, nil
}

func (s *businessStub) DecideVerification(
	ctx context.Context,
	actorID, companyID, requestID uuid.UUID,
	expectedCompany, expectedRequest int64,
	decision verification.Decision,
	reason string,
) (*verification.Request, int64, error) {
	if err := s.record(
		ctx,
		"DecideVerification",
		actorID,
		companyID,
		requestID,
		expectedCompany,
		expectedRequest,
		decision,
		reason,
	); err != nil {
		return nil, 0, err
	}

	return s.verificationValue, s.version, nil
}

func (s *businessStub) BlockCompany(ctx context.Context, actorID, companyID uuid.UUID, expectedCompany int64, reason string) (readmodel.Company, error) {
	if err := s.record(ctx, "BlockCompany", actorID, companyID, expectedCompany, reason); err != nil {
		return readmodel.Company{}, err
	}

	return s.companyValue, nil
}

func (s *businessStub) UnblockCompany(ctx context.Context, actorID, companyID uuid.UUID, expectedCompany int64, reason string) (readmodel.Company, error) {
	if err := s.record(ctx, "UnblockCompany", actorID, companyID, expectedCompany, reason); err != nil {
		return readmodel.Company{}, err
	}

	return s.companyValue, nil
}

func (s *businessStub) GetVerificationRequest(ctx context.Context, actorID, companyID uuid.UUID, requestID uuid.UUID) (*verification.Request, int64, error) {
	if err := s.record(ctx, "GetVerificationRequest", actorID, companyID, requestID); err != nil {
		return nil, 0, err
	}

	return s.verificationValue, s.version, nil
}

func (s *businessStub) ListVerificationRequests(
	ctx context.Context,
	actorID, companyID uuid.UUID,
	statuses []verification.Status,
	limit int,
	beforeOrdinal int64,
) (readmodel.VerificationPage, int64, error) {
	if err := s.record(ctx, "ListVerificationRequests", actorID, companyID, statuses, limit, beforeOrdinal); err != nil {
		return readmodel.VerificationPage{}, 0, err
	}

	return s.verificationPage, s.version, nil
}

func (s *businessStub) InviteMember(
	ctx context.Context,
	actorID, companyID, requestID, inviteeID uuid.UUID,
	expectedCompany int64,
	proposedRole role.Role,
	expiresAt time.Time,
) (*invitation.Invitation, int64, error) {
	if err := s.record(
		ctx,
		"InviteMember",
		actorID,
		companyID,
		requestID,
		inviteeID,
		expectedCompany,
		proposedRole,
		expiresAt,
	); err != nil {
		return nil, 0, err
	}

	return s.invitationValue, s.version, nil
}

func (s *businessStub) GetInvitation(ctx context.Context, actorID, companyID, invitationID uuid.UUID) (*invitation.Invitation, int64, error) {
	if err := s.record(ctx, "GetInvitation", actorID, companyID, invitationID); err != nil {
		return nil, 0, err
	}

	return s.invitationValue, s.version, nil
}

func (s *businessStub) RevokeInvitation(
	ctx context.Context,
	actorID, companyID, invitationID uuid.UUID,
	expectedCompany, expectedInvitation int64,
) (*invitation.Invitation, int64, error) {
	if err := s.record(ctx, "RevokeInvitation", actorID, companyID, invitationID, expectedCompany, expectedInvitation); err != nil {
		return nil, 0, err
	}

	return s.invitationValue, s.version, nil
}

func (s *businessStub) AcceptInvitation(
	ctx context.Context,
	actorID, companyID, invitationID uuid.UUID,
	expectedCompany, expectedInvitation int64,
) (*invitation.Invitation, *member.Member, int64, error) {
	if err := s.record(ctx, "AcceptInvitation", actorID, companyID, invitationID, expectedCompany, expectedInvitation); err != nil {
		return nil, nil, 0, err
	}

	return s.invitationValue, s.memberValue, s.version, nil
}

func (s *businessStub) ChangeRole(
	ctx context.Context,
	actorID, companyID, memberID uuid.UUID,
	expectedCompany, expectedMember int64,
	nextRole role.Role,
) (*member.Member, int64, error) {
	if err := s.record(ctx, "ChangeRole", actorID, companyID, memberID, expectedCompany, expectedMember, nextRole); err != nil {
		return nil, 0, err
	}

	return s.memberValue, s.version, nil
}

func (s *businessStub) GrantOwnership(ctx context.Context, actorID, companyID, memberID uuid.UUID, expectedCompany, expectedMember int64) (*member.Member, int64, error) {
	if err := s.record(ctx, "GrantOwnership", actorID, companyID, memberID, expectedCompany, expectedMember); err != nil {
		return nil, 0, err
	}

	return s.memberValue, s.version, nil
}

func (s *businessStub) SuspendMember(
	ctx context.Context,
	actorID, companyID, memberID uuid.UUID,
	expectedCompany, expectedMember int64,
	reason string,
) (*member.Member, int64, error) {
	if err := s.record(ctx, "SuspendMember", actorID, companyID, memberID, expectedCompany, expectedMember, reason); err != nil {
		return nil, 0, err
	}

	return s.memberValue, s.version, nil
}

func (s *businessStub) RestoreMember(ctx context.Context, actorID, companyID, memberID uuid.UUID, expectedCompany, expectedMember int64) (*member.Member, int64, error) {
	if err := s.record(ctx, "RestoreMember", actorID, companyID, memberID, expectedCompany, expectedMember); err != nil {
		return nil, 0, err
	}

	return s.memberValue, s.version, nil
}

func (s *businessStub) RemoveMember(
	ctx context.Context,
	actorID, companyID, memberID uuid.UUID,
	expectedCompany, expectedMember int64,
	reason string,
) (*member.Member, int64, error) {
	if err := s.record(ctx, "RemoveMember", actorID, companyID, memberID, expectedCompany, expectedMember, reason); err != nil {
		return nil, 0, err
	}

	return s.memberValue, s.version, nil
}

func (s *businessStub) LeaveCompany(
	ctx context.Context,
	actorID, companyID uuid.UUID,
	expectedCompany, expectedMember int64,
	reason string,
) (*member.Member, int64, error) {
	if err := s.record(ctx, "LeaveCompany", actorID, companyID, expectedCompany, expectedMember, reason); err != nil {
		return nil, 0, err
	}

	return s.memberValue, s.version, nil
}

func (s *businessStub) ListMembers(
	ctx context.Context,
	actorID, companyID uuid.UUID,
	statuses []member.Status,
	limit int,
	cursor *readmodel.Cursor,
) (readmodel.MemberPage, int64, error) {
	if err := s.record(ctx, "ListMembers", actorID, companyID, statuses, limit, cursor); err != nil {
		return readmodel.MemberPage{}, 0, err
	}

	return s.memberPage, s.version, nil
}

func (s *businessStub) ListInvitations(
	ctx context.Context,
	actorID, companyID uuid.UUID,
	statuses []invitation.Status,
	limit int,
	cursor *readmodel.Cursor,
) (readmodel.InvitationPage, int64, error) {
	if err := s.record(ctx, "ListInvitations", actorID, companyID, statuses, limit, cursor); err != nil {
		return readmodel.InvitationPage{}, 0, err
	}

	return s.invitationPage, s.version, nil
}

type rpcFixture struct {
	stub              *businessStub
	conn              *grpc.ClientConn
	server            *grpcserver.Server
	registry          *prometheus.Registry
	actor             uuid.UUID
	requestID         uuid.UUID
	now               time.Time
	companyProto      *pb.Company
	memberProto       *pb.Member
	invitationProto   *pb.Invitation
	verificationProto *pb.VerificationRequest
}

func newRPCFixture(t *testing.T, modify func(*businessStub), timeouts *interceptor.MethodTimeoutConfig) *rpcFixture {
	t.Helper()
	now := time.Date(2026, 12, 10, 12, 0, 0, 123456000, time.UTC)
	actor := uuid.New()
	c := &company.Company{
		ID: uuid.New(),
		Profile: company.Profile{
			Name:         "Acme",
			Description:  "Employer",
			WebsiteURL:   "https://example.com",
			Registration: registration.Details{LegalName: "Acme LLC", Country: "US", Number: "123"},
		},
		Lifecycle: company.Active,
		Version:   5,
		CreatedAt: now,
		UpdatedAt: now,
	}
	m := &member.Member{
		ID:         uuid.New(),
		CompanyID:  c.ID,
		IdentityID: actor,
		Role:       role.Owner,
		Status:     member.Active,
		Version:    7,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	inv := &invitation.Invitation{
		ID:                uuid.New(),
		CompanyID:         c.ID,
		InviteeIdentityID: uuid.New(),
		ProposedRole:      role.Admin,
		Status:            invitation.Pending,
		InvitedBy:         actor,
		ExpiresAt:         now.Add(time.Hour),
		Version:           2,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	v := &verification.Request{
		ID:                    uuid.New(),
		CompanyID:             c.ID,
		SubmittedBy:           actor,
		Ordinal:               3,
		Status:                verification.Pending,
		SubmittedRegistration: c.Profile.Registration,
		SubmittedAt:           now,
		Version:               4,
	}
	stub := &businessStub{calls: make(chan invocation, 50), companyValue: readmodel.Company{Company: c, VerificationState: verification.AwaitingReview, LatestVerificationRequestID: v.ID}, memberValue: m, invitationValue: inv, verificationValue: v, version: c.Version,
		memberPage: readmodel.MemberPage{Members: []*member.Member{m}}, invitationPage: readmodel.InvitationPage{Invitations: []*invitation.Invitation{inv}}, verificationPage: readmodel.VerificationPage{Requests: []*verification.Request{v}},
	}

	result := &rpcFixture{stub: stub, actor: actor, requestID: uuid.New(), now: now}
	result.companyProto = &pb.Company{
		Id: c.ID.String(),
		Details: &pb.CompanyDetails{
			Name:         "Acme",
			Description:  "Employer",
			WebsiteUrl:   "https://example.com",
			Registration: &pb.RegistrationDetails{LegalName: "Acme LLC", Country: "US", Number: "123"},
		},
		Lifecycle:                   pb.CompanyLifecycle_COMPANY_LIFECYCLE_ACTIVE,
		VerificationState:           pb.VerificationState_VERIFICATION_STATE_PENDING,
		Version:                     5,
		CreatedAt:                   timestamppb.New(now),
		UpdatedAt:                   timestamppb.New(now),
		LatestVerificationRequestId: v.ID.String(),
	}

	result.memberProto = &pb.Member{
		Id:         m.ID.String(),
		CompanyId:  c.ID.String(),
		IdentityId: actor.String(),
		Role:       pb.MemberRole_MEMBER_ROLE_OWNER,
		Status:     pb.MemberStatus_MEMBER_STATUS_ACTIVE,
		Version:    7,
		CreatedAt:  timestamppb.New(now),
		UpdatedAt:  timestamppb.New(now),
	}

	result.invitationProto = &pb.Invitation{
		Id:                inv.ID.String(),
		CompanyId:         c.ID.String(),
		InviteeIdentityId: inv.InviteeIdentityID.String(),
		ProposedRole:      pb.MemberRole_MEMBER_ROLE_ADMIN,
		Status:            pb.InvitationStatus_INVITATION_STATUS_PENDING,
		InvitedBy:         actor.String(),
		ExpiresAt:         timestamppb.New(inv.ExpiresAt),
		Version:           2,
		CreatedAt:         timestamppb.New(now),
		UpdatedAt:         timestamppb.New(now),
	}

	result.verificationProto = &pb.VerificationRequest{
		Id:                    v.ID.String(),
		CompanyId:             c.ID.String(),
		SubmittedBy:           actor.String(),
		Ordinal:               3,
		Status:                pb.VerificationRequestStatus_VERIFICATION_REQUEST_STATUS_PENDING,
		SubmittedRegistration: &pb.RegistrationDetails{LegalName: "Acme LLC", Country: "US", Number: "123"},
		SubmittedAt:           timestamppb.New(now),
		Version:               4,
	}

	if modify != nil {
		modify(stub)
	}
	companies, err := companyhandler.NewHandler(stub)
	if err != nil {
		t.Fatal(err)
	}
	memberships, err := membershiphandler.NewHandler(stub)
	if err != nil {
		t.Fatal(err)
	}
	registry := prometheus.NewRegistry()
	metrics, err := interceptor.NewMetrics(interceptor.MetricsConfig{Namespace: "company_test", Subsystem: "grpc"}, registry)
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server, err := NewServer(grpcserver.Config{Addr: "127.0.0.1:0"}, logger, metrics, companies, memberships, timeouts)
	if err != nil {
		t.Fatal(err)
	}
	listener := bufconn.Listen(1024 * 1024)
	done := make(chan error, 1)
	go func() { done <- server.GRPC().Serve(listener) }()
	t.Cleanup(func() { server.GRPC().Stop(); _ = listener.Close(); <-done })
	conn, err := grpc.NewClient(
		"passthrough:///company",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	result.conn = conn
	result.server = server
	result.registry = registry
	return result
}

func (s *businessStub) ListMyMemberships(ctx context.Context, actor uuid.UUID) ([]*member.Member, error) {
	return []*member.Member{s.memberValue}, s.record(ctx, "ListMyMemberships", actor)
}
