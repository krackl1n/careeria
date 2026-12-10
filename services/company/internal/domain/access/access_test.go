package access

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
)

func TestGrantRequirePlatform(t *testing.T) {
	for _, tc := range []struct {
		name  string
		grant Grant
		want  error
	}{
		{name: "platform", grant: Grant{Scope: Platform}},
		{
			name:  "owner is not platform operator",
			grant: Grant{Scope: Membership, Role: role.Owner},
			want:  domain.ErrForbidden,
		},
		{name: "empty grant", want: domain.ErrForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.grant.RequirePlatform(); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestGrantRequireMember(t *testing.T) {
	for _, tc := range []struct {
		name    string
		scope   Scope
		role    role.Role
		status  member.Status
		foreign bool
		blocked bool
		want    error
	}{
		{name: "active role", scope: Membership, role: role.Admin, status: member.Active},
		{
			name:   "stale role",
			scope:  Membership,
			role:   role.Owner,
			status: member.Active,
			want:   domain.ErrForbidden,
		},
		{
			name:   "suspended",
			scope:  Membership,
			role:   role.Admin,
			status: member.Suspended,
			want:   domain.ErrForbidden,
		},
		{
			name:    "foreign identity",
			scope:   Membership,
			role:    role.Admin,
			status:  member.Active,
			foreign: true,
			want:    domain.ErrForbidden,
		},
		{
			name:   "platform does not bypass member commands",
			scope:  Platform,
			role:   role.Admin,
			status: member.Active,
			want:   domain.ErrForbidden,
		},
		{
			name:    "blocked company",
			scope:   Membership,
			role:    role.Admin,
			status:  member.Active,
			blocked: true,
			want:    domain.ErrState,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now().UTC()
			identity := uuid.New()
			c := &company.Company{ID: uuid.New(), Lifecycle: company.Active, CreatedAt: now, UpdatedAt: now, Version: 1}
			m := &member.Member{CompanyID: c.ID, IdentityID: identity, Role: role.Admin, Status: tc.status}
			if tc.foreign {
				identity = uuid.New()
			}
			if tc.blocked {
				c.Lifecycle = company.Blocked
			}
			err := (Grant{Scope: tc.scope, Role: tc.role}).RequireMember(c, m, identity)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestGrantRequireAccess(t *testing.T) {
	for _, tc := range []struct {
		name  string
		grant Grant
		want  error
	}{
		{name: "platform reader", grant: Grant{Scope: Platform}},
		{
			name:  "membership needs local evidence",
			grant: Grant{Scope: Membership, Role: role.Owner},
			want:  domain.ErrForbidden,
		},
		{name: "unknown scope", grant: Grant{Scope: Scope(99)}, want: domain.ErrForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.grant.RequireAccess(&company.Company{}, nil, uuid.New()); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}
