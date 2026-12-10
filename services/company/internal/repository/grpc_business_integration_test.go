package repository_test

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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	companygrpc "github.com/krackl1n/careeria/services/company/internal/transport/grpc"
	companyhandler "github.com/krackl1n/careeria/services/company/internal/transport/grpc/company"
	membershiphandler "github.com/krackl1n/careeria/services/company/internal/transport/grpc/membership"
)

func TestGRPCBusinessFlow(t *testing.T) {
	for _, tc := range []struct {
		name     string
		decision pb.VerificationDecision
		state    pb.VerificationState
	}{
		{
			name:     "approved company",
			decision: pb.VerificationDecision_VERIFICATION_DECISION_APPROVE,
			state:    pb.VerificationState_VERIFICATION_STATE_VERIFIED,
		},
		{
			name:     "rejected company",
			decision: pb.VerificationDecision_VERIFICATION_DECISION_REJECT,
			state:    pb.VerificationState_VERIFICATION_STATE_REJECTED,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			companies, err := companyhandler.NewHandler(s.companies)
			if err != nil {
				t.Fatal(err)
			}
			memberships, err := membershiphandler.NewHandler(s.membership)
			if err != nil {
				t.Fatal(err)
			}
			metrics, err := interceptor.NewMetrics(interceptor.MetricsConfig{}, prometheus.NewRegistry())
			if err != nil {
				t.Fatal(err)
			}
			logger := slog.New(slog.NewTextHandler(io.Discard, nil))
			server, err := companygrpc.NewServer(grpcserver.Config{Addr: "127.0.0.1:0"}, logger, metrics, companies, memberships, nil)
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
			companyClient := pb.NewCompanyServiceClient(conn)
			memberClient := pb.NewMembershipServiceClient(conn)
			ownerCtx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", s.db.actor.String()))
			created, err := companyClient.CreateCompany(
				ownerCtx,
				&pb.CreateCompanyRequest{
					CreateRequestId: uuid.NewString(),
					Details: &pb.CompanyDetailsInput{
						Name:         "Acme",
						Registration: &pb.RegistrationInput{LegalName: "Acme LLC", Country: "US", Number: "123"},
					},
				},
			)
			if err != nil {
				t.Fatal(err)
			}
			if created.Owner.Role != pb.MemberRole_MEMBER_ROLE_OWNER || created.Company.VerificationState != pb.VerificationState_VERIFICATION_STATE_UNVERIFIED {
				t.Fatal("wrong creation state")
			}
			_, err = memberClient.RemoveMember(
				ownerCtx,
				&pb.RemoveMemberRequest{
					CompanyId:              created.Company.Id,
					MemberId:               created.Owner.Id,
					ExpectedCompanyVersion: 1,
					ExpectedVersion:        1,
				},
			)
			if status.Code(err) != codes.FailedPrecondition {
				t.Fatalf("last owner error=%v", err)
			}
			invitee := uuid.New()
			invited, err := memberClient.InviteMember(
				ownerCtx,
				&pb.InviteMemberRequest{
					CompanyId:              created.Company.Id,
					ExpectedCompanyVersion: 1,
					CreateRequestId:        uuid.NewString(),
					InviteeIdentityId:      invitee.String(),
					ProposedRole:           pb.MemberRole_MEMBER_ROLE_RECRUITER,
					ExpiresAt:              timestamppb.New(s.clock.now.Add(time.Hour)),
				},
			)
			if err != nil {
				t.Fatal(err)
			}
			recipientCtx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", invitee.String()))
			accepted, err := memberClient.AcceptInvitation(
				recipientCtx,
				&pb.AcceptInvitationRequest{
					CompanyId:              created.Company.Id,
					InvitationId:           invited.Invitation.Id,
					ExpectedCompanyVersion: invited.CompanyVersion,
					ExpectedVersion:        invited.Invitation.Version,
				},
			)
			if err != nil {
				t.Fatal(err)
			}
			if accepted.Member.IdentityId != invitee.String() || accepted.Member.Status != pb.MemberStatus_MEMBER_STATUS_ACTIVE {
				t.Fatal("wrong acceptance identity or state")
			}
			listed, err := memberClient.ListMembers(
				ownerCtx,
				&pb.ListMembersRequest{
					CompanyId: created.Company.Id,
					Statuses:  []pb.MemberStatus{pb.MemberStatus_MEMBER_STATUS_ACTIVE},
					PageSize:  1,
				},
			)
			if err != nil {
				t.Fatal(err)
			}
			if len(listed.Members) != 1 || listed.NextPageToken == "" {
				t.Fatal("pagination missing")
			}
			next, err := memberClient.ListMembers(
				ownerCtx,
				&pb.ListMembersRequest{
					CompanyId: created.Company.Id,
					Statuses:  []pb.MemberStatus{pb.MemberStatus_MEMBER_STATUS_ACTIVE},
					PageSize:  1,
					PageToken: listed.NextPageToken,
				},
			)
			if err != nil || len(next.Members) != 1 || next.Members[0].Id == listed.Members[0].Id || next.NextPageToken != "" {
				t.Fatalf("next page=%v,error=%v", next, err)
			}
			submitted, err := companyClient.SubmitVerification(
				ownerCtx,
				&pb.SubmitVerificationRequest{
					CompanyId:              created.Company.Id,
					ExpectedCompanyVersion: accepted.CompanyVersion,
					CreateRequestId:        uuid.NewString(),
				},
			)
			if err != nil {
				t.Fatal(err)
			}
			reviewer := uuid.New()
			reviewerCtx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", reviewer.String()))
			decided, err := companyClient.DecideVerification(
				reviewerCtx,
				&pb.DecideVerificationRequest{
					CompanyId:              created.Company.Id,
					VerificationRequestId:  submitted.VerificationRequest.Id,
					ExpectedCompanyVersion: submitted.CompanyVersion,
					ExpectedVersion:        submitted.VerificationRequest.Version,
					Decision:               tc.decision,
					Reason:                 "review",
				},
			)
			if err != nil {
				t.Fatal(err)
			}
			if decided.VerificationRequest.DecidedBy != reviewer.String() {
				t.Fatal("reviewer principal lost")
			}
			current, err := companyClient.GetCompany(ownerCtx, &pb.GetCompanyRequest{CompanyId: created.Company.Id})
			if err != nil || current.Company.VerificationState != tc.state {
				t.Fatalf("company=%v,error=%v", current, err)
			}
		})
	}
}
