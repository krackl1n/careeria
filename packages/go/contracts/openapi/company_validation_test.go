package openapi

import (
	"testing"
	"time"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestCreateCompanyRequestValidation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		details *pb.CompanyDetailsInput
		valid   bool
	}{
		{name: "minimal company", details: &pb.CompanyDetailsInput{Name: "Employer"}, valid: true},
		{name: "complete registration", details: &pb.CompanyDetailsInput{Name: "Employer", Registration: &pb.RegistrationInput{LegalName: "Employer LLC", Country: "RU", Number: "123"}}, valid: true},
		{name: "missing details"},
		{name: "blank name", details: &pb.CompanyDetailsInput{Name: " "}},
		{name: "country shape", details: &pb.CompanyDetailsInput{Name: "Employer", Registration: &pb.RegistrationInput{Country: "RUS"}}},
		{name: "website protocol", details: &pb.CompanyDetailsInput{Name: "Employer", WebsiteUrl: "file:///etc/passwd"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := &pb.CreateCompanyRequest{CreateRequestId: "e16fbd01-c912-42b0-9a7a-f57acf31e334", Details: tc.details}
			if err := request.ValidateAll(); (err == nil) != tc.valid {
				t.Fatalf("valid=%v,error=%v", tc.valid, err)
			}
		})
	}
}

func TestInviteMemberRequestValidation(t *testing.T) {
	for _, tc := range []struct {
		name       string
		role       pb.MemberRole
		expiration *timestamppb.Timestamp
		valid      bool
	}{
		{name: "recruiter", role: pb.MemberRole_MEMBER_ROLE_RECRUITER, expiration: timestamppb.New(time.Now().Add(time.Hour)), valid: true},
		{name: "replay retains original expiry", role: pb.MemberRole_MEMBER_ROLE_ADMIN, expiration: timestamppb.New(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)), valid: true},
		{name: "owner", role: pb.MemberRole_MEMBER_ROLE_OWNER, expiration: timestamppb.New(time.Now().Add(time.Hour))},
		{name: "unknown role", role: pb.MemberRole(999), expiration: timestamppb.New(time.Now().Add(time.Hour))},
		{name: "missing expiration", role: pb.MemberRole_MEMBER_ROLE_RECRUITER},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := "e16fbd01-c912-42b0-9a7a-f57acf31e334"
			request := &pb.InviteMemberRequest{CompanyId: id, ExpectedCompanyVersion: 1, CreateRequestId: id, InviteeIdentityId: id, ProposedRole: tc.role, ExpiresAt: tc.expiration}
			if err := request.ValidateAll(); (err == nil) != tc.valid {
				t.Fatalf("valid=%v,error=%v", tc.valid, err)
			}
		})
	}
}

func TestChangeRoleRequestValidation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		role    pb.MemberRole
		version int64
		valid   bool
	}{
		{"admin", pb.MemberRole_MEMBER_ROLE_ADMIN, 1, true},
		{"hiring manager", pb.MemberRole_MEMBER_ROLE_HIRING_MANAGER, 1, true},
		{"ownership uses separate RPC", pb.MemberRole_MEMBER_ROLE_OWNER, 1, false},
		{"missing version", pb.MemberRole_MEMBER_ROLE_RECRUITER, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := "e16fbd01-c912-42b0-9a7a-f57acf31e334"
			request := &pb.ChangeRoleRequest{CompanyId: id, MemberId: id, ExpectedCompanyVersion: tc.version, ExpectedVersion: tc.version, Role: tc.role}
			if err := request.ValidateAll(); (err == nil) != tc.valid {
				t.Fatalf("valid=%v,error=%v", tc.valid, err)
			}
		})
	}
}

func TestListMembersRequestValidation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		size     int32
		statuses []pb.MemberStatus
		valid    bool
	}{
		{"page", 20, []pb.MemberStatus{pb.MemberStatus_MEMBER_STATUS_ACTIVE}, true},
		{"upper bound", 100, []pb.MemberStatus{pb.MemberStatus_MEMBER_STATUS_ACTIVE, pb.MemberStatus_MEMBER_STATUS_REMOVED}, true},
		{"missing size", 0, []pb.MemberStatus{pb.MemberStatus_MEMBER_STATUS_ACTIVE}, false},
		{"too large", 101, []pb.MemberStatus{pb.MemberStatus_MEMBER_STATUS_ACTIVE}, false},
		{"missing states", 20, nil, false},
		{"duplicate states", 20, []pb.MemberStatus{pb.MemberStatus_MEMBER_STATUS_ACTIVE, pb.MemberStatus_MEMBER_STATUS_ACTIVE}, false},
		{"unknown state", 20, []pb.MemberStatus{pb.MemberStatus(999)}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := &pb.ListMembersRequest{CompanyId: "e16fbd01-c912-42b0-9a7a-f57acf31e334", PageSize: tc.size, Statuses: tc.statuses}
			if err := request.ValidateAll(); (err == nil) != tc.valid {
				t.Fatalf("valid=%v,error=%v", tc.valid, err)
			}
		})
	}
}
