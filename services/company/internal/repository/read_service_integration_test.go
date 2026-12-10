package repository_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func TestServiceGetCompany(t *testing.T) {
	for _, tc := range []struct {
		name    string
		foreign bool
		want    apperr.Kind
	}{
		{name: "member sees company"}, {name: "foreign identity denied", foreign: true, want: apperr.Forbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			actor := s.db.actor
			if tc.foreign {
				actor = uuid.New()
			}
			got, err := s.companies.GetCompany(t.Context(), actor, c.ID)
			requireKind(t, err, tc.want)
			if tc.want == "" && got.Company.ID != c.ID {
				t.Fatal("wrong company")
			}
		})
	}
}

func TestServiceGetInvitation(t *testing.T) {
	for _, tc := range []struct {
		name      string
		recipient bool
		foreign   bool
		want      apperr.Kind
	}{
		{name: "recipient without membership", recipient: true}, {name: "company owner"}, {name: "unrelated identity", foreign: true, want: apperr.Forbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			inv, version, err := s.membership.InviteMember(t.Context(), s.db.actor, c.ID, uuid.New(), uuid.New(), 1, role.Admin, s.clock.now.Add(time.Hour))
			requireKind(t, err, "")
			actor := s.db.actor
			if tc.recipient {
				actor = inv.InviteeIdentityID
			}
			if tc.foreign {
				actor = uuid.New()
			}
			got, gotVersion, err := s.membership.GetInvitation(t.Context(), actor, c.ID, inv.ID)
			requireKind(t, err, tc.want)
			if tc.want == "" && (got.ID != inv.ID || gotVersion != version) {
				t.Fatal("wrong invitation or company version")
			}
		})
	}
}

func TestServiceGetVerificationRequest(t *testing.T) {
	for _, tc := range []struct {
		name    string
		foreign bool
		want    apperr.Kind
	}{
		{name: "member reads snapshot"}, {name: "foreign identity denied", foreign: true, want: apperr.Forbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			request, version, err := s.companies.SubmitVerification(t.Context(), s.db.actor, c.ID, uuid.New(), 1)
			requireKind(t, err, "")
			actor := s.db.actor
			if tc.foreign {
				actor = uuid.New()
			}
			got, gotVersion, err := s.companies.GetVerificationRequest(t.Context(), actor, c.ID, request.ID)
			requireKind(t, err, tc.want)
			if tc.want == "" && (got.ID != request.ID || gotVersion != version) {
				t.Fatal("wrong verification snapshot")
			}
		})
	}
}

func TestServiceListMembers(t *testing.T) {
	for _, tc := range []struct {
		name    string
		foreign bool
		want    apperr.Kind
	}{
		{name: "each page checks permissions"}, {name: "foreign identity denied", foreign: true, want: apperr.Forbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			s.db.member(t, c, role.Admin)
			actor := s.db.actor
			if tc.foreign {
				actor = uuid.New()
			}
			before := s.authorization.calls.Load()
			page, version, err := s.membership.ListMembers(t.Context(), actor, c.ID, []member.Status{member.Active}, 1, nil)
			requireKind(t, err, tc.want)
			if tc.want != "" {
				return
			}
			if page.Next == nil || version != 1 {
				t.Fatal("missing page cursor or company version")
			}
			_, _, err = s.membership.ListMembers(t.Context(), actor, c.ID, []member.Status{member.Active}, 1, page.Next)
			requireKind(t, err, "")
			if s.authorization.calls.Load() != before+2 {
				t.Fatal("second page skipped authorization")
			}
		})
	}
}

func TestServiceListInvitations(t *testing.T) {
	for _, status := range []invitation.Status{invitation.Pending, invitation.Revoked} {
		t.Run(string(status), func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			inv, version, err := s.membership.InviteMember(t.Context(), s.db.actor, c.ID, uuid.New(), uuid.New(), 1, role.Admin, s.clock.now.Add(time.Hour))
			requireKind(t, err, "")
			if status == invitation.Revoked {
				_, version, err = s.membership.RevokeInvitation(t.Context(), s.db.actor, c.ID, inv.ID, version, 1)
				requireKind(t, err, "")
			}
			page, gotVersion, err := s.membership.ListInvitations(t.Context(), s.db.actor, c.ID, []invitation.Status{status}, 10, nil)
			requireKind(t, err, "")
			if len(page.Invitations) != 1 || gotVersion != version {
				t.Fatal("wrong invitation list")
			}
		})
	}
}

func TestServiceListVerificationRequests(t *testing.T) {
	for _, status := range []verification.Status{verification.Pending, verification.Rejected} {
		t.Run(string(status), func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			request, version, err := s.companies.SubmitVerification(t.Context(), s.db.actor, c.ID, uuid.New(), 1)
			requireKind(t, err, "")
			if status == verification.Rejected {
				_, version, err = s.companies.DecideVerification(t.Context(), uuid.New(), c.ID, request.ID, version, 1, verification.Reject, "review")
				requireKind(t, err, "")
			}
			page, gotVersion, err := s.companies.ListVerificationRequests(t.Context(), s.db.actor, c.ID, []verification.Status{status}, 10, 0)
			requireKind(t, err, "")
			if len(page.Requests) != 1 || gotVersion != version {
				t.Fatal("wrong verification list")
			}
		})
	}
}
