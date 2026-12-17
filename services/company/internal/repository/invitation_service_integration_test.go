package repository_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func TestServiceInviteMember(t *testing.T) {
	for _, tc := range []struct {
		name     string
		existing bool
		removed  bool
		replay   bool
		expired  bool
		pending  bool
		want     apperr.Kind
	}{
		{name: "new invitation"},
		{name: "same create key replay", replay: true},
		{name: "active member cannot be invited", existing: true, want: apperr.FailedPrecondition},
		{name: "removed member can be invited", existing: true, removed: true},
		{name: "pending invitation blocks another", pending: true, want: apperr.FailedPrecondition},
		{name: "expired pending replaced", pending: true, expired: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			invitee := uuid.New()
			if tc.existing {
				m := s.db.member(t, c, role.Admin)
				invitee = m.IdentityID
				if tc.removed {
					if err := m.Remove(1, s.clock.now); err != nil {
						t.Fatal(err)
					}
					if err := s.db.members.Update(t.Context(), m, 1); err != nil {
						t.Fatal(err)
					}
				}
			}
			key := uuid.New()
			expires := s.clock.now.Add(time.Hour)
			version := int64(1)
			var previous *invitation.Invitation
			if tc.pending || tc.replay {
				first, v, err := s.membership.InviteMember(t.Context(), s.db.actor, c.ID, key, invitee, version, role.Recruiter, expires)
				requireKind(t, err, "")
				previous = first
				if !tc.replay {
					version = v
					key = uuid.New()
				}
			}
			if tc.expired {
				s.clock.now = expires
				expires = expires.Add(time.Hour)
			}
			got, _, err := s.membership.InviteMember(t.Context(), s.db.actor, c.ID, key, invitee, version, role.Recruiter, expires)
			requireKind(t, err, tc.want)
			if tc.want != "" {
				return
			}
			if got.Status != invitation.Pending {
				t.Fatalf("status=%s", got.Status)
			}
			if tc.replay && got.ID != previous.ID {
				t.Fatal("replay duplicated invitation")
			}
			if tc.expired {
				old, err := s.db.invitations.GetByID(t.Context(), c.ID, previous.ID)
				if err != nil || old.Status != invitation.Expired {
					t.Fatalf("old pending not expired: %+v %v", old, err)
				}
			}
		})
	}
}

func TestServiceAcceptInvitation(t *testing.T) {
	for _, tc := range []struct {
		name         string
		removed      bool
		active       bool
		suspended    bool
		expired      bool
		blocked      bool
		foreign      bool
		stale        bool
		retryRemoved bool
		want         apperr.Kind
	}{
		{name: "new member"}, {name: "removed membership rejoins", removed: true},
		{name: "active membership rejected", active: true, want: apperr.FailedPrecondition},
		{name: "suspended membership rejected", suspended: true, want: apperr.FailedPrecondition},
		{name: "expiry enforced without worker", expired: true, want: apperr.FailedPrecondition},
		{name: "blocked company", blocked: true, want: apperr.FailedPrecondition},
		{name: "foreign recipient", foreign: true, want: apperr.Forbidden},
		{name: "stale version", stale: true, want: apperr.Aborted},
		{name: "accepted replay does not reactivate removed member", retryRemoved: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			invitee := uuid.New()
			inv, version, err := s.membership.InviteMember(t.Context(), s.db.actor, c.ID, uuid.New(), invitee, 1, role.Recruiter, s.clock.now.Add(time.Hour))
			requireKind(t, err, "")
			var prior *member.Member
			if tc.removed || tc.active || tc.suspended {
				prior, err = member.New(uuid.New(), c.ID, invitee, role.Admin, s.clock.now)
				if err != nil {
					t.Fatal(err)
				}
				if err := s.db.members.Create(t.Context(), prior); err != nil {
					t.Fatal(err)
				}
				if tc.removed {
					err = prior.Remove(1, s.clock.now)
				}
				if tc.suspended {
					err = prior.Suspend(1, s.clock.now)
				}
				if err != nil {
					t.Fatal(err)
				}
				if tc.removed || tc.suspended {
					if err := s.db.members.Update(t.Context(), prior, 1); err != nil {
						t.Fatal(err)
					}
				}
			}
			if tc.expired {
				s.clock.now = inv.ExpiresAt
			}
			if tc.blocked {
				blocked, err := s.companies.BlockCompany(t.Context(), uuid.New(), c.ID, version, "review")
				requireKind(t, err, "")
				version = blocked.Company.Version
			}
			if tc.foreign {
				invitee = uuid.New()
			}
			if tc.stale {
				version--
			}
			got, m, newVersion, err := s.membership.AcceptInvitation(t.Context(), invitee, c.ID, inv.ID, version, inv.Version)
			requireKind(t, err, tc.want)
			if tc.want != "" {
				return
			}
			if got.Status != invitation.Accepted || m.Status != member.Active || m.Role != role.Recruiter || newVersion != version+1 {
				t.Fatal("invalid acceptance state")
			}
			if prior != nil && prior.ID != m.ID {
				t.Fatal("rejoin replaced membership identity")
			}
			if tc.retryRemoved {
				_, removedVersion, err := s.membership.RemoveMember(t.Context(), s.db.actor, c.ID, m.ID, newVersion, m.Version, "removed")
				requireKind(t, err, "")
				beforeEvents := countRows(t, s.db, "outbox_messages")
				s.clock.now = inv.ExpiresAt.Add(time.Hour)
				_, again, currentVersion, err := s.membership.AcceptInvitation(t.Context(), invitee, c.ID, inv.ID, version, inv.Version)
				requireKind(t, err, "")
				if again.Status != member.Removed || currentVersion != removedVersion || countRows(t, s.db, "outbox_messages") != beforeEvents {
					t.Fatal("acceptance replay changed removed membership")
				}
			}
		})
	}
}

func TestServiceRevokeInvitation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		accepted bool
		want     apperr.Kind
	}{
		{name: "pending revoked"}, {name: "accepted cannot be revoked", accepted: true, want: apperr.FailedPrecondition},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			inv, version, err := s.membership.InviteMember(t.Context(), s.db.actor, c.ID, uuid.New(), uuid.New(), 1, role.Admin, s.clock.now.Add(time.Hour))
			requireKind(t, err, "")
			if tc.accepted {
				inv, _, version, err = s.membership.AcceptInvitation(t.Context(), inv.InviteeIdentityID, c.ID, inv.ID, version, inv.Version)
				requireKind(t, err, "")
			}
			got, _, err := s.membership.RevokeInvitation(t.Context(), s.db.actor, c.ID, inv.ID, version, inv.Version)
			requireKind(t, err, tc.want)
			if tc.want == "" && got.Status != invitation.Revoked {
				t.Fatal("revocation not saved")
			}
		})
	}
}

func TestServiceInviteMemberChecksIdentity(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input error
		want  apperr.Kind
	}{
		{name: "unknown recipient", input: domain.ErrNotFound, want: apperr.NotFound},
		{name: "identity unavailable", input: errors.New("identity offline"), want: apperr.Unavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			s.authorization.identityError = tc.input
			_, _, err := s.membership.InviteMember(t.Context(), s.db.actor, c.ID, uuid.New(), uuid.New(), 1, role.Admin, s.clock.now.Add(time.Hour))
			requireKind(t, err, tc.want)
			if countRows(t, s.db, "company_invitations") != 0 || s.companyVersion(t, c.ID) != 1 {
				t.Fatal("unverified identity caused a write")
			}
		})
	}
}
