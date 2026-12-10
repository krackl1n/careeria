package converter

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

func TestCompany(t *testing.T) {
	for _, tc := range []struct {
		name         string
		blocked      bool
		verified     bool
		missing      bool
		badTimestamp bool
		want         codes.Code
	}{
		{name: "unverified", want: codes.OK}, {name: "blocked and verified", blocked: true, verified: true, want: codes.OK},
		{name: "missing entity", missing: true, want: codes.Internal}, {name: "invalid timestamp", badTimestamp: true, want: codes.Internal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now().UTC()
			actor := uuid.New()
			value := readmodel.Company{
				Company: &company.Company{
					ID:        uuid.New(),
					Profile:   company.Profile{Name: "Acme"},
					Lifecycle: company.Active,
					Version:   2,
					CreatedAt: now,
					UpdatedAt: now,
				},
				VerificationState: verification.Unverified,
			}
			if tc.blocked {
				value.Company.Lifecycle = company.Blocked
				value.Company.BlockedAt = now
				value.Company.BlockedBy = actor
				value.Company.BlockReason = "review"
			}
			if tc.verified {
				value.VerificationState = verification.Verified
				value.VerifiedAt = now
				value.LatestVerificationRequestID = uuid.New()
			}
			if tc.missing {
				value.Company = nil
			}
			if tc.badTimestamp {
				value.Company.CreatedAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
			}
			got, err := Company(value)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v", err)
			}
			if tc.want != codes.OK {
				return
			}
			if tc.blocked && (got.Block == nil || got.Block.BlockedBy != actor.String() || got.Block.Reason != "review") {
				t.Fatal("block metadata lost")
			}
			if !tc.blocked && got.Block != nil {
				t.Fatal("unexpected block metadata")
			}
			if tc.verified && (got.VerificationState != pb.VerificationState_VERIFICATION_STATE_VERIFIED || !got.VerifiedAt.AsTime().Equal(now)) {
				t.Fatal("verification metadata lost")
			}
			if !tc.verified && (got.VerifiedAt != nil || got.LatestVerificationRequestId != "") {
				t.Fatal("absent optional fields became nonempty")
			}
		})
	}
}

func TestMember(t *testing.T) {
	for _, tc := range []struct {
		name   string
		role   role.Role
		status member.Status
		want   codes.Code
	}{
		{name: "active owner", role: role.Owner, status: member.Active, want: codes.OK},
		{name: "suspended manager", role: role.HiringManager, status: member.Suspended, want: codes.OK},
		{name: "unknown role", role: "OTHER", status: member.Active, want: codes.Internal},
		{name: "unknown status", role: role.Admin, status: "OTHER", want: codes.Internal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now().UTC()
			got, err := Member(&member.Member{
				ID:         uuid.New(),
				CompanyID:  uuid.New(),
				IdentityID: uuid.New(),
				Role:       tc.role,
				Status:     tc.status,
				CreatedAt:  now,
				UpdatedAt:  now,
				Version:    1,
			})
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v", err)
			}
			if tc.want == codes.OK && (got.Role == 0 || got.Status == 0) {
				t.Fatal("enum conversion lost")
			}
		})
	}
}

func TestInvitation(t *testing.T) {
	for _, accepted := range []bool{false, true} {
		t.Run(map[bool]string{false: "pending", true: "accepted"}[accepted], func(t *testing.T) {
			now := time.Now().UTC()
			value := &invitation.Invitation{
				ID:                uuid.New(),
				CompanyID:         uuid.New(),
				InviteeIdentityID: uuid.New(),
				ProposedRole:      role.Recruiter,
				Status:            invitation.Pending,
				InvitedBy:         uuid.New(),
				ExpiresAt:         now.Add(time.Hour),
				CreatedAt:         now,
				UpdatedAt:         now,
				Version:           1,
			}
			if accepted {
				value.Status = invitation.Accepted
				value.AcceptedAt = now
			}
			got, err := Invitation(value)
			if err != nil {
				t.Fatal(err)
			}
			if (got.AcceptedAt != nil) != accepted {
				t.Fatal("acceptance metadata incorrect")
			}
		})
	}
}

func TestVerificationRequest(t *testing.T) {
	for _, decided := range []bool{false, true} {
		t.Run(map[bool]string{false: "pending", true: "decided"}[decided], func(t *testing.T) {
			now := time.Now().UTC()
			value := &verification.Request{
				ID:          uuid.New(),
				CompanyID:   uuid.New(),
				SubmittedBy: uuid.New(),
				Ordinal:     2,
				Status:      verification.Pending,
				SubmittedAt: now,
				Version:     1,
			}
			if decided {
				value.Status = verification.Rejected
				value.DecidedBy = uuid.New()
				value.DecidedAt = now
				value.DecisionReason = "review"
			}
			got, err := VerificationRequest(value)
			if err != nil {
				t.Fatal(err)
			}
			if (got.DecidedAt != nil) != decided || (got.DecidedBy != "") != decided {
				t.Fatal("decision metadata incorrect")
			}
			if decided && got.DecisionReason != "review" {
				t.Fatal("decision reason lost")
			}
		})
	}
}
