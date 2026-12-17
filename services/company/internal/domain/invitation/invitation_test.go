package invitation

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
)

func invitation(t *testing.T) (*Invitation, *company.Company) {
	t.Helper()
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	parent, err := company.New(uuid.New(), company.Profile{Name: "Employer"}, now)
	if err != nil {
		t.Fatal(err)
	}
	entity, err := New(uuid.New(), parent, uuid.New(), uuid.New(), role.Recruiter, now.Add(time.Hour), now)
	if err != nil {
		t.Fatal(err)
	}

	return entity, parent
}

func TestNew(t *testing.T) {
	for _, tc := range []struct {
		name    string
		role    role.Role
		expired bool
		blocked bool
		want    error
	}{
		{name: "invitation", role: role.Admin},
		{name: "owner invitation", role: role.Owner, want: domain.ErrOwnershipGrantRequired},
		{name: "invalid expiration", role: role.Admin, expired: true, want: domain.ErrInvalid},
		{name: "blocked company", role: role.Admin, blocked: true, want: domain.ErrState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base, parent := invitation(t)
			if tc.blocked {
				if err := parent.Block(uuid.New(), "operator block", base.CreatedAt); err != nil {
					t.Fatal(err)
				}
			}
			expires := base.ExpiresAt
			if tc.expired {
				expires = base.CreatedAt
			}
			entity, err := New(uuid.New(), parent, uuid.New(), uuid.New(), tc.role, expires, base.CreatedAt)
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err == nil && (entity.Status != Pending || entity.Version != 1 || entity.ProposedRole != tc.role) {
				t.Fatal("incorrect invitation state")
			}
		})
	}
}

func TestAccept(t *testing.T) {
	for _, tc := range []struct {
		name     string
		foreign  bool
		deadline bool
		blocked  bool
		revoked  bool
		repeat   bool
		want     error
	}{
		{name: "valid"}, {name: "wrong recipient", foreign: true, want: domain.ErrForbidden}, {name: "deadline", deadline: true, want: domain.ErrExpired}, {name: "blocked company", blocked: true, want: domain.ErrState}, {name: "revoked", revoked: true, want: domain.ErrState}, {name: "accepted retry after deadline", repeat: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entity, parent := invitation(t)
			actor := entity.InviteeIdentityID
			if tc.foreign {
				actor = uuid.New()
			}
			if tc.blocked {
				if err := parent.Block(uuid.New(), "operator block", entity.CreatedAt); err != nil {
					t.Fatal(err)
				}
			}
			if tc.revoked {
				if err := entity.Revoke(entity.CreatedAt); err != nil {
					t.Fatal(err)
				}
			}
			if tc.repeat {
				if err := entity.Accept(actor, parent, entity.CreatedAt); err != nil {
					t.Fatal(err)
				}
			}
			before := *entity
			now := entity.CreatedAt.Add(time.Minute)
			if tc.deadline || tc.repeat {
				now = entity.ExpiresAt
			}
			err := entity.Accept(actor, parent, now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v,want=%v", err, tc.want)
			}
			if err != nil || tc.repeat {
				if *entity != before {
					t.Fatal("failure or retry changed invitation")
				}
				return
			}
			if entity.Status != Accepted || entity.AcceptedAt != now || entity.Version != 2 {
				t.Fatal("acceptance lost metadata")
			}
		})
	}
}

func TestRevoke(t *testing.T) {
	for _, tc := range []struct {
		name     string
		accepted bool
		want     error
	}{{"pending", false, nil}, {"accepted", true, domain.ErrState}} {
		t.Run(tc.name, func(t *testing.T) {
			entity, parent := invitation(t)
			if tc.accepted {
				if err := entity.Accept(entity.InviteeIdentityID, parent, entity.CreatedAt); err != nil {
					t.Fatal(err)
				}
			}
			before := *entity
			err := entity.Revoke(entity.CreatedAt.Add(time.Minute))
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err != nil && *entity != before {
				t.Fatal("failed revocation mutated invitation")
			}
			if err == nil && entity.Status != Revoked {
				t.Fatal("revocation lost")
			}
		})
	}
}

func TestExpire(t *testing.T) {
	for _, tc := range []struct {
		name     string
		early    bool
		accepted bool
		repeat   bool
		want     error
	}{
		{name: "at deadline"}, {name: "early", early: true, want: domain.ErrNotExpired}, {name: "accepted", accepted: true, want: domain.ErrState}, {name: "expiry retry", repeat: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entity, parent := invitation(t)
			if tc.accepted {
				if err := entity.Accept(entity.InviteeIdentityID, parent, entity.CreatedAt); err != nil {
					t.Fatal(err)
				}
			}
			if tc.repeat {
				if err := entity.Expire(entity.ExpiresAt); err != nil {
					t.Fatal(err)
				}
			}
			before := *entity
			now := entity.ExpiresAt
			if tc.early {
				now = now.Add(-time.Nanosecond)
			}
			err := entity.Expire(now)
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err != nil || tc.repeat {
				if *entity != before {
					t.Fatal("failure or retry mutated invitation")
				}
				return
			}
			if entity.Status != Expired {
				t.Fatal("expiry lost")
			}
		})
	}
}
