package grpc

import (
	"reflect"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

type rpcCase struct {
	name       string
	method     string
	request    func(*rpcFixture) proto.Message
	response   func(*rpcFixture) proto.Message
	attributes func(*rpcFixture) []any
	empty      func() proto.Message
	output     func() proto.Message
}

func rpcCases() []rpcCase {
	return []rpcCase{
		{name: "CreateCompany", method: pb.CompanyService_CreateCompany_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.CreateCompanyRequest{
					CreateRequestId: f.requestID.String(),
					Details: &pb.CompanyDetailsInput{
						Name:         "Acme",
						Description:  "Employer",
						WebsiteUrl:   "https://example.com",
						Registration: &pb.RegistrationInput{LegalName: "Acme LLC", Country: "US", Number: "123"},
					},
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.CreateCompanyResponse{Company: f.companyProto, Owner: f.memberProto}
			},
			attributes: func(f *rpcFixture) []any { return []any{f.requestID, f.stub.companyValue.Company.Profile} },
			empty:      func() proto.Message { return &pb.CreateCompanyRequest{} }, output: func() proto.Message { return &pb.CreateCompanyResponse{} },
		},
		{name: "GetCompany", method: pb.CompanyService_GetCompany_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.GetCompanyRequest{CompanyId: f.stub.companyValue.Company.ID.String()}
			},
			response:   func(f *rpcFixture) proto.Message { return &pb.GetCompanyResponse{Company: f.companyProto} },
			attributes: func(f *rpcFixture) []any { return []any{f.stub.companyValue.Company.ID} },
			empty:      func() proto.Message { return &pb.GetCompanyRequest{} }, output: func() proto.Message { return &pb.GetCompanyResponse{} },
		},
		{name: "UpdateCompany", method: pb.CompanyService_UpdateCompany_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.UpdateCompanyRequest{
					CompanyId:       f.stub.companyValue.Company.ID.String(),
					ExpectedVersion: 5,
					Details: &pb.CompanyDetailsInput{
						Name:         "Acme",
						Description:  "Employer",
						WebsiteUrl:   "https://example.com",
						Registration: &pb.RegistrationInput{LegalName: "Acme LLC", Country: "US", Number: "123"},
					},
				}
			},
			response: func(f *rpcFixture) proto.Message { return &pb.UpdateCompanyResponse{Company: f.companyProto} },
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.companyValue.Company.ID, int64(5), f.stub.companyValue.Company.Profile}
			},
			empty: func() proto.Message { return &pb.UpdateCompanyRequest{} }, output: func() proto.Message { return &pb.UpdateCompanyResponse{} },
		},
		{name: "SubmitVerification", method: pb.CompanyService_SubmitVerification_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.SubmitVerificationRequest{
					CompanyId:              f.stub.companyValue.Company.ID.String(),
					CreateRequestId:        f.requestID.String(),
					ExpectedCompanyVersion: 5,
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.SubmitVerificationResponse{VerificationRequest: f.verificationProto, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any { return []any{f.stub.companyValue.Company.ID, f.requestID, int64(5)} },
			empty:      func() proto.Message { return &pb.SubmitVerificationRequest{} }, output: func() proto.Message { return &pb.SubmitVerificationResponse{} },
		},
		{name: "DecideVerification", method: pb.CompanyService_DecideVerification_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.DecideVerificationRequest{
					CompanyId:              f.stub.companyValue.Company.ID.String(),
					VerificationRequestId:  f.stub.verificationValue.ID.String(),
					ExpectedCompanyVersion: 5,
					ExpectedVersion:        7,
					Decision:               pb.VerificationDecision_VERIFICATION_DECISION_APPROVE,
					Reason:                 "reason",
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.DecideVerificationResponse{VerificationRequest: f.verificationProto, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{
					f.stub.companyValue.Company.ID,
					f.stub.verificationValue.ID,
					int64(5),
					int64(7),
					verification.Approve,
					"reason",
				}
			},
			empty: func() proto.Message { return &pb.DecideVerificationRequest{} }, output: func() proto.Message { return &pb.DecideVerificationResponse{} },
		},
		{name: "BlockCompany", method: pb.CompanyService_BlockCompany_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.BlockCompanyRequest{CompanyId: f.stub.companyValue.Company.ID.String(), ExpectedVersion: 5, Reason: "reason"}
			},
			response:   func(f *rpcFixture) proto.Message { return &pb.BlockCompanyResponse{Company: f.companyProto} },
			attributes: func(f *rpcFixture) []any { return []any{f.stub.companyValue.Company.ID, int64(5), "reason"} },
			empty:      func() proto.Message { return &pb.BlockCompanyRequest{} }, output: func() proto.Message { return &pb.BlockCompanyResponse{} },
		},
		{name: "UnblockCompany", method: pb.CompanyService_UnblockCompany_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.UnblockCompanyRequest{CompanyId: f.stub.companyValue.Company.ID.String(), ExpectedVersion: 5, Reason: "reason"}
			},
			response:   func(f *rpcFixture) proto.Message { return &pb.UnblockCompanyResponse{Company: f.companyProto} },
			attributes: func(f *rpcFixture) []any { return []any{f.stub.companyValue.Company.ID, int64(5), "reason"} },
			empty:      func() proto.Message { return &pb.UnblockCompanyRequest{} }, output: func() proto.Message { return &pb.UnblockCompanyResponse{} },
		},
		{name: "GetVerificationRequest", method: pb.CompanyService_GetVerificationRequest_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.GetVerificationRequestRequest{
					CompanyId:             f.stub.companyValue.Company.ID.String(),
					VerificationRequestId: f.stub.verificationValue.ID.String(),
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.GetVerificationRequestResponse{VerificationRequest: f.verificationProto, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any { return []any{f.stub.companyValue.Company.ID, f.stub.verificationValue.ID} },
			empty:      func() proto.Message { return &pb.GetVerificationRequestRequest{} }, output: func() proto.Message { return &pb.GetVerificationRequestResponse{} },
		},
		{name: "ListVerificationRequests", method: pb.CompanyService_ListVerificationRequests_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.ListVerificationRequestsRequest{
					CompanyId: f.stub.companyValue.Company.ID.String(),
					Statuses:  []pb.VerificationRequestStatus{pb.VerificationRequestStatus_VERIFICATION_REQUEST_STATUS_PENDING},
					PageSize:  2,
					PageToken: "",
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.ListVerificationRequestsResponse{VerificationRequests: []*pb.VerificationRequest{f.verificationProto}, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.companyValue.Company.ID, []verification.Status{verification.Pending}, int(2), int64(0)}
			},
			empty: func() proto.Message { return &pb.ListVerificationRequestsRequest{} }, output: func() proto.Message { return &pb.ListVerificationRequestsResponse{} },
		},
		{name: "InviteMember", method: pb.MembershipService_InviteMember_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.InviteMemberRequest{
					CompanyId:              f.stub.companyValue.Company.ID.String(),
					CreateRequestId:        f.requestID.String(),
					InviteeIdentityId:      f.stub.invitationValue.InviteeIdentityID.String(),
					ExpectedCompanyVersion: 5,
					ProposedRole:           pb.MemberRole_MEMBER_ROLE_ADMIN,
					ExpiresAt:              timestamppb.New(f.now.Add(time.Hour)),
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.InviteMemberResponse{Invitation: f.invitationProto, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{
					f.stub.companyValue.Company.ID,
					f.requestID,
					f.stub.invitationValue.InviteeIdentityID,
					int64(5),
					role.Admin,
					f.now.Add(time.Hour),
				}
			},
			empty: func() proto.Message { return &pb.InviteMemberRequest{} }, output: func() proto.Message { return &pb.InviteMemberResponse{} },
		},
		{name: "GetInvitation", method: pb.MembershipService_GetInvitation_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.GetInvitationRequest{
					CompanyId:    f.stub.companyValue.Company.ID.String(),
					InvitationId: f.stub.invitationValue.ID.String(),
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.GetInvitationResponse{Invitation: f.invitationProto, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any { return []any{f.stub.companyValue.Company.ID, f.stub.invitationValue.ID} },
			empty:      func() proto.Message { return &pb.GetInvitationRequest{} }, output: func() proto.Message { return &pb.GetInvitationResponse{} },
		},
		{name: "RevokeInvitation", method: pb.MembershipService_RevokeInvitation_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.RevokeInvitationRequest{
					CompanyId:              f.stub.companyValue.Company.ID.String(),
					InvitationId:           f.stub.invitationValue.ID.String(),
					ExpectedCompanyVersion: 5,
					ExpectedVersion:        7,
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.RevokeInvitationResponse{Invitation: f.invitationProto, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.companyValue.Company.ID, f.stub.invitationValue.ID, int64(5), int64(7)}
			},
			empty: func() proto.Message { return &pb.RevokeInvitationRequest{} }, output: func() proto.Message { return &pb.RevokeInvitationResponse{} },
		},
		{name: "AcceptInvitation", method: pb.MembershipService_AcceptInvitation_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.AcceptInvitationRequest{
					CompanyId:              f.stub.companyValue.Company.ID.String(),
					InvitationId:           f.stub.invitationValue.ID.String(),
					ExpectedCompanyVersion: 5,
					ExpectedVersion:        7,
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.AcceptInvitationResponse{Invitation: f.invitationProto, Member: f.memberProto, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.companyValue.Company.ID, f.stub.invitationValue.ID, int64(5), int64(7)}
			},
			empty: func() proto.Message { return &pb.AcceptInvitationRequest{} }, output: func() proto.Message { return &pb.AcceptInvitationResponse{} },
		},
		{name: "ChangeRole", method: pb.MembershipService_ChangeRole_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.ChangeRoleRequest{
					CompanyId:              f.stub.companyValue.Company.ID.String(),
					MemberId:               f.stub.memberValue.ID.String(),
					ExpectedCompanyVersion: 5,
					ExpectedVersion:        7,
					Role:                   pb.MemberRole_MEMBER_ROLE_ADMIN,
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.ChangeRoleResponse{Member: f.memberProto, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.companyValue.Company.ID, f.stub.memberValue.ID, int64(5), int64(7), role.Admin}
			},
			empty: func() proto.Message { return &pb.ChangeRoleRequest{} }, output: func() proto.Message { return &pb.ChangeRoleResponse{} },
		},
		{name: "GrantOwnership", method: pb.MembershipService_GrantOwnership_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.GrantOwnershipRequest{
					CompanyId:              f.stub.companyValue.Company.ID.String(),
					MemberId:               f.stub.memberValue.ID.String(),
					ExpectedCompanyVersion: 5,
					ExpectedVersion:        7,
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.GrantOwnershipResponse{Member: f.memberProto, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.companyValue.Company.ID, f.stub.memberValue.ID, int64(5), int64(7)}
			},
			empty: func() proto.Message { return &pb.GrantOwnershipRequest{} }, output: func() proto.Message { return &pb.GrantOwnershipResponse{} },
		},
		{name: "SuspendMember", method: pb.MembershipService_SuspendMember_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.SuspendMemberRequest{
					CompanyId:              f.stub.companyValue.Company.ID.String(),
					MemberId:               f.stub.memberValue.ID.String(),
					ExpectedCompanyVersion: 5,
					ExpectedVersion:        7,
					Reason:                 "reason",
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.SuspendMemberResponse{Member: f.memberProto, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.companyValue.Company.ID, f.stub.memberValue.ID, int64(5), int64(7), "reason"}
			},
			empty: func() proto.Message { return &pb.SuspendMemberRequest{} }, output: func() proto.Message { return &pb.SuspendMemberResponse{} },
		},
		{name: "RestoreMember", method: pb.MembershipService_RestoreMember_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.RestoreMemberRequest{
					CompanyId:              f.stub.companyValue.Company.ID.String(),
					MemberId:               f.stub.memberValue.ID.String(),
					ExpectedCompanyVersion: 5,
					ExpectedVersion:        7,
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.RestoreMemberResponse{Member: f.memberProto, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.companyValue.Company.ID, f.stub.memberValue.ID, int64(5), int64(7)}
			},
			empty: func() proto.Message { return &pb.RestoreMemberRequest{} }, output: func() proto.Message { return &pb.RestoreMemberResponse{} },
		},
		{name: "RemoveMember", method: pb.MembershipService_RemoveMember_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.RemoveMemberRequest{
					CompanyId:              f.stub.companyValue.Company.ID.String(),
					MemberId:               f.stub.memberValue.ID.String(),
					ExpectedCompanyVersion: 5,
					ExpectedVersion:        7,
					Reason:                 "reason",
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.RemoveMemberResponse{Member: f.memberProto, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.companyValue.Company.ID, f.stub.memberValue.ID, int64(5), int64(7), "reason"}
			},
			empty: func() proto.Message { return &pb.RemoveMemberRequest{} }, output: func() proto.Message { return &pb.RemoveMemberResponse{} },
		},
		{name: "LeaveCompany", method: pb.MembershipService_LeaveCompany_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.LeaveCompanyRequest{
					CompanyId:              f.stub.companyValue.Company.ID.String(),
					ExpectedCompanyVersion: 5,
					ExpectedMemberVersion:  7,
					Reason:                 "reason",
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.LeaveCompanyResponse{Member: f.memberProto, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any { return []any{f.stub.companyValue.Company.ID, int64(5), int64(7), "reason"} },
			empty:      func() proto.Message { return &pb.LeaveCompanyRequest{} }, output: func() proto.Message { return &pb.LeaveCompanyResponse{} },
		},
		{name: "ListMembers", method: pb.MembershipService_ListMembers_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.ListMembersRequest{
					CompanyId: f.stub.companyValue.Company.ID.String(),
					Statuses:  []pb.MemberStatus{pb.MemberStatus_MEMBER_STATUS_ACTIVE},
					PageSize:  2,
					PageToken: "",
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.ListMembersResponse{Members: []*pb.Member{f.memberProto}, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{f.stub.companyValue.Company.ID, []member.Status{member.Active}, int(2), (*readmodel.Cursor)(nil)}
			},
			empty: func() proto.Message { return &pb.ListMembersRequest{} }, output: func() proto.Message { return &pb.ListMembersResponse{} },
		},
		{name: "ListInvitations", method: pb.MembershipService_ListInvitations_FullMethodName,
			request: func(f *rpcFixture) proto.Message {
				return &pb.ListInvitationsRequest{
					CompanyId: f.stub.companyValue.Company.ID.String(),
					Statuses:  []pb.InvitationStatus{pb.InvitationStatus_INVITATION_STATUS_PENDING},
					PageSize:  2,
					PageToken: "",
				}
			},
			response: func(f *rpcFixture) proto.Message {
				return &pb.ListInvitationsResponse{Invitations: []*pb.Invitation{f.invitationProto}, CompanyVersion: 5}
			},
			attributes: func(f *rpcFixture) []any {
				return []any{
					f.stub.companyValue.Company.ID,
					[]invitation.Status{invitation.Pending},
					int(2),
					(*readmodel.Cursor)(nil),
				}
			},
			empty: func() proto.Message { return &pb.ListInvitationsRequest{} }, output: func() proto.Message { return &pb.ListInvitationsResponse{} },
		},
	}
}

func TestRPCHandlers(t *testing.T) {
	for _, tc := range rpcCases() {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			ctx := metadata.NewOutgoingContext(
				t.Context(),
				metadata.Pairs(
					"x-principal-sub",
					f.actor.String(),
					"x-request-id",
					"request-123",
					"x-correlation-id",
					"correlation-123",
				),
			)
			out := tc.output()
			var headers metadata.MD
			if err := f.conn.Invoke(ctx, tc.method, tc.request(f), out, grpc.Header(&headers)); err != nil {
				t.Fatal(err)
			}
			got := <-f.stub.calls
			if got.Method != tc.name || got.Actor != f.actor || !reflect.DeepEqual(got.Attributes, tc.attributes(f)) {
				t.Fatalf("service call=%+v, want attributes=%#v", got, tc.attributes(f))
			}
			if !proto.Equal(out, tc.response(f)) {
				t.Fatalf("response=%v, want %v", out, tc.response(f))
			}
			if got.RequestID != "request-123" || got.CorrelationID != "correlation-123" || len(headers.Get("x-request-id")) != 1 || headers.Get("x-request-id")[0] != "request-123" {
				t.Fatal("request metadata was not propagated")
			}
		})
	}
}

func TestRPCValidationRejectsEmptyRequests(t *testing.T) {
	for _, tc := range rpcCases() {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			err := f.conn.Invoke(ctx, tc.method, tc.empty(), tc.output())
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("error=%v", err)
			}
			if len(f.stub.calls) != 0 {
				t.Fatal("invalid request reached service")
			}
		})
	}
}
