package converter

import (
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

func TestToListMembersInput(t *testing.T) {
	for _, tc := range []struct {
		name             string
		change           func(*pageToken)
		differentCompany bool
		differentFilters bool
		malformed        string
		reordered        bool
		want             codes.Code
	}{
		{name: "valid cursor", want: codes.OK},
		{name: "filter order is irrelevant", reordered: true, want: codes.OK},
		{name: "other company", differentCompany: true, want: codes.InvalidArgument},
		{name: "other filters", differentFilters: true, want: codes.InvalidArgument},
		{
			name:   "other collection",
			change: func(p *pageToken) { p.Scope.Collection = "invitations" },
			want:   codes.InvalidArgument,
		},
		{
			name:   "unsupported token version",
			change: func(p *pageToken) { p.Version = 99 },
			want:   codes.InvalidArgument,
		},
		{name: "missing time", change: func(p *pageToken) { p.Time = nil }, want: codes.InvalidArgument},
		{name: "missing ID", change: func(p *pageToken) { p.ID = nil }, want: codes.InvalidArgument},
		{
			name:   "zero ID",
			change: func(p *pageToken) { id := uuid.Nil; p.ID = &id },
			want:   codes.InvalidArgument,
		},
		{
			name:   "mixed cursor shapes",
			change: func(p *pageToken) { p.Ordinal = 3 },
			want:   codes.InvalidArgument,
		},
		{name: "malformed base64", malformed: "!", want: codes.InvalidArgument},
		{
			name:      "invalid JSON",
			malformed: base64.RawURLEncoding.EncodeToString([]byte("{")),
			want:      codes.InvalidArgument,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			companyID := uuid.New()
			at := time.Now().UTC()
			id := uuid.New()
			token := pageToken{
				Version: 1,
				Scope:   newPageScope(companyID, "members", []member.Status{member.Active, member.Suspended}),
				Time:    &at,
				ID:      &id,
			}
			if tc.change != nil {
				tc.change(&token)
			}
			value, err := encodeToken(token)
			if err != nil {
				t.Fatal(err)
			}
			req := &pb.ListMembersRequest{
				CompanyId: companyID.String(),
				Statuses:  []pb.MemberStatus{pb.MemberStatus_MEMBER_STATUS_ACTIVE, pb.MemberStatus_MEMBER_STATUS_SUSPENDED},
				PageSize:  5,
				PageToken: value,
			}
			if tc.differentCompany {
				req.CompanyId = uuid.NewString()
			}
			if tc.differentFilters {
				req.Statuses = []pb.MemberStatus{pb.MemberStatus_MEMBER_STATUS_ACTIVE}
			}
			if tc.reordered {
				req.Statuses[0], req.Statuses[1] = req.Statuses[1], req.Statuses[0]
			}
			if tc.malformed != "" {
				req.PageToken = tc.malformed
			}
			got, err := ToListMembersInput(req)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want %s", err, tc.want)
			}
			if tc.want == codes.OK && (got.Cursor == nil || got.Cursor.ID != id || !got.Cursor.Time.Equal(at) || got.Limit != 5) {
				t.Fatalf("cursor or limit lost: %+v", got)
			}
		})
	}
}

func TestFromListMembersOutput(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cursor *readmodel.Cursor
		want   codes.Code
	}{
		{name: "no continuation", want: codes.OK},
		{
			name:   "next page",
			cursor: &readmodel.Cursor{Time: time.Now().UTC(), ID: uuid.New()},
			want:   codes.OK,
		},
		{name: "bad next cursor", cursor: &readmodel.Cursor{}, want: codes.Internal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := uuid.New()
			filters := []member.Status{member.Active}
			out, err := FromListMembersOutput(readmodel.MemberPage{Next: tc.cursor}, 3, id, filters)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v", err)
			}
			if tc.want != codes.OK {
				return
			}
			got, err := ToListMembersInput(&pb.ListMembersRequest{
				CompanyId: id.String(),
				Statuses:  []pb.MemberStatus{pb.MemberStatus_MEMBER_STATUS_ACTIVE},
				PageSize:  2,
				PageToken: out.NextPageToken,
			})
			if err != nil {
				t.Fatal(err)
			}
			if tc.cursor == nil && got.Cursor != nil {
				t.Fatal("unexpected continuation")
			}
			if tc.cursor != nil && (got.Cursor == nil || got.Cursor.ID != tc.cursor.ID || !got.Cursor.Time.Equal(tc.cursor.Time)) {
				t.Fatal("continuation cursor changed")
			}
		})
	}
}

func TestToListInvitationsInput(t *testing.T) {
	for _, collection := range []string{"invitations", "members"} {
		t.Run(collection, func(t *testing.T) {
			id := uuid.New()
			cursor := &readmodel.Cursor{Time: time.Now().UTC(), ID: uuid.New()}
			token, err := encodeCursor(cursor, newPageScope(id, collection, []invitation.Status{invitation.Pending}))
			if err != nil {
				t.Fatal(err)
			}
			got, err := ToListInvitationsInput(&pb.ListInvitationsRequest{
				CompanyId: id.String(),
				Statuses:  []pb.InvitationStatus{pb.InvitationStatus_INVITATION_STATUS_PENDING},
				PageSize:  2,
				PageToken: token,
			})
			want := codes.OK
			if collection != "invitations" {
				want = codes.InvalidArgument
			}
			if status.Code(err) != want {
				t.Fatalf("error=%v", err)
			}
			if want == codes.OK && got.Cursor.ID != cursor.ID {
				t.Fatal("invitation cursor lost")
			}
		})
	}
}

func TestToListVerificationRequestsInput(t *testing.T) {
	for _, tc := range []struct {
		name       string
		ordinal    int64
		otherShape bool
		want       codes.Code
	}{
		{name: "ordinal page", ordinal: 5, want: codes.OK},
		{name: "zero ordinal", want: codes.InvalidArgument},
		{name: "negative ordinal", ordinal: -1, want: codes.InvalidArgument},
		{name: "timestamp cursor prohibited", ordinal: 5, otherShape: true, want: codes.InvalidArgument},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := uuid.New()
			token := pageToken{
				Version: 1,
				Scope:   newPageScope(id, "verifications", []verification.Status{verification.Pending}),
				Ordinal: tc.ordinal,
			}
			if tc.otherShape {
				at := time.Now().UTC()
				token.Time = &at
			}
			raw, err := json.Marshal(token)
			if err != nil {
				t.Fatal(err)
			}
			value := base64.RawURLEncoding.EncodeToString(raw)
			got, err := ToListVerificationRequestsInput(&pb.ListVerificationRequestsRequest{
				CompanyId: id.String(),
				Statuses:  []pb.VerificationRequestStatus{pb.VerificationRequestStatus_VERIFICATION_REQUEST_STATUS_PENDING},
				PageSize:  2,
				PageToken: value,
			})
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v", err)
			}
			if tc.want == codes.OK && got.BeforeOrdinal != tc.ordinal {
				t.Fatal("ordinal lost")
			}
		})
	}
}

func TestFromListVerificationRequestsOutput(t *testing.T) {
	for _, tc := range []struct {
		name    string
		ordinal int64
		want    codes.Code
	}{
		{name: "last page", want: codes.OK}, {name: "next page", ordinal: 7, want: codes.OK}, {name: "bad page", ordinal: -1, want: codes.Internal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := uuid.New()
			filters := []verification.Status{verification.Pending}
			out, err := FromListVerificationRequestsOutput(readmodel.VerificationPage{NextOrdinal: tc.ordinal}, 3, id, filters)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v", err)
			}
			if tc.want != codes.OK {
				return
			}
			got, err := ToListVerificationRequestsInput(&pb.ListVerificationRequestsRequest{
				CompanyId: id.String(),
				Statuses:  []pb.VerificationRequestStatus{pb.VerificationRequestStatus_VERIFICATION_REQUEST_STATUS_PENDING},
				PageSize:  2,
				PageToken: out.NextPageToken,
			})
			if err != nil || got.BeforeOrdinal != tc.ordinal {
				t.Fatalf("ordinal=%d,error=%v", got.BeforeOrdinal, err)
			}
		})
	}
}
