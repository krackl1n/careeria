package member

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
)

func membership(t *testing.T, r role.Role, status Status) *Member {
	t.Helper()
	m, err := New(uuid.New(), uuid.New(), uuid.New(), r, time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	m.Status = status
	return m
}

func TestChangeRole(t *testing.T) {
	for _, tc := range []struct {
		name   string
		role   role.Role
		status Status
		next   role.Role
		owners int
		want   error
	}{
		{"last owner", role.Owner, Active, role.Admin, 1, domain.ErrLastOwner},
		{"another owner exists", role.Owner, Active, role.Admin, 2, nil},
		{"ordinary role change", role.Recruiter, Active, role.HiringManager, 1, nil},
		{
			"ownership uses separate grant",
			role.Admin,
			Active,
			role.Owner,
			1,
			domain.ErrOwnershipGrantRequired,
		},
		{"suspended member", role.Admin, Suspended, role.Recruiter, 1, domain.ErrState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := membership(t, tc.role, tc.status)
			before := *m
			err := m.ChangeRole(tc.next, tc.owners, m.UpdatedAt.Add(time.Minute))
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v,want=%v", err, tc.want)
			}
			if err != nil {
				if *m != before {
					t.Fatal("failed role change mutated member")
				}
				return
			}
			if m.Role != tc.next || m.Version != before.Version+1 {
				t.Fatal("role change lost")
			}
		})
	}
}

func TestGrantOwnership(t *testing.T) {
	for _, tc := range []struct {
		name   string
		role   role.Role
		status Status
		want   error
	}{
		{"active member", role.Admin, Active, nil}, {"suspended member", role.Admin, Suspended, domain.ErrState}, {"already owner", role.Owner, Active, domain.ErrState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := membership(t, tc.role, tc.status)
			before := *m
			err := m.GrantOwnership(m.UpdatedAt.Add(time.Minute))
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err != nil {
				if *m != before {
					t.Fatal("failed ownership grant mutated member")
				}
				return
			}
			if m.Role != role.Owner || m.Status != Active {
				t.Fatal("ownership grant lost")
			}
		})
	}
}

func TestSuspend(t *testing.T) {
	for _, tc := range []struct {
		name   string
		role   role.Role
		status Status
		owners int
		want   error
	}{
		{"last owner", role.Owner, Active, 1, domain.ErrLastOwner}, {"two owners", role.Owner, Active, 2, nil}, {"recruiter", role.Recruiter, Active, 1, nil}, {"already suspended", role.Admin, Suspended, 1, domain.ErrState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := membership(t, tc.role, tc.status)
			before := *m
			err := m.Suspend(tc.owners, m.UpdatedAt.Add(time.Minute))
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err != nil {
				if *m != before {
					t.Fatal("failed suspension mutated member")
				}
				return
			}
			if m.Status != Suspended || m.Role != tc.role {
				t.Fatal("suspension lost role")
			}
		})
	}
}

func TestRemove(t *testing.T) {
	for _, tc := range []struct {
		name   string
		role   role.Role
		status Status
		owners int
		want   error
	}{
		{"last active owner", role.Owner, Active, 1, domain.ErrLastOwner}, {"two active owners", role.Owner, Active, 2, nil}, {"suspended owner", role.Owner, Suspended, 1, nil}, {"removed member", role.Admin, Removed, 1, domain.ErrState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := membership(t, tc.role, tc.status)
			before := *m
			err := m.Remove(tc.owners, m.UpdatedAt.Add(time.Minute))
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err != nil {
				if *m != before {
					t.Fatal("failed removal mutated member")
				}
				return
			}
			if m.Status != Removed || m.Role != tc.role {
				t.Fatal("removal lost stored role")
			}
		})
	}
}

func TestLeave(t *testing.T) {
	for _, tc := range []struct {
		name    string
		foreign bool
		role    role.Role
		want    error
	}{
		{"own membership", false, role.Admin, nil}, {"another identity", true, role.Admin, domain.ErrForbidden}, {"last owner", false, role.Owner, domain.ErrLastOwner},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := membership(t, tc.role, Active)
			before := *m
			actor := m.IdentityID
			if tc.foreign {
				actor = uuid.New()
			}
			err := m.Leave(actor, 1, m.UpdatedAt.Add(time.Minute))
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err != nil && *m != before {
				t.Fatal("failed leave mutated membership")
			}
			if err == nil && m.Status != Removed {
				t.Fatal("leave did not remove membership")
			}
		})
	}
}

func TestReinstate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status Status
		want   error
	}{
		{"suspended", Suspended, nil}, {"removed requires invitation", Removed, domain.ErrState}, {"already active", Active, domain.ErrState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := membership(t, role.HiringManager, tc.status)
			before := *m
			err := m.Reinstate(m.UpdatedAt.Add(time.Minute))
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err != nil && *m != before {
				t.Fatal("failed reinstatement mutated membership")
			}
			if err == nil && (m.Status != Active || m.Role != role.HiringManager) {
				t.Fatal("reinstatement lost role")
			}
		})
	}
}

func TestRejoin(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status Status
		role   role.Role
		want   error
	}{
		{"removed invited again", Removed, role.Recruiter, nil}, {"suspended requires reinstatement", Suspended, role.Recruiter, domain.ErrState}, {"active member", Active, role.Recruiter, domain.ErrState}, {"invitation cannot restore ownership", Removed, role.Owner, domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := membership(t, role.Admin, tc.status)
			before := *m
			err := m.Rejoin(tc.role, m.UpdatedAt.Add(time.Minute))
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err != nil {
				if *m != before {
					t.Fatal("failed rejoin mutated member")
				}
				return
			}
			if m.Status != Active || m.Role != tc.role || m.ID != before.ID || m.IdentityID != before.IdentityID {
				t.Fatal("rejoin did not reuse membership with invited role")
			}
		})
	}
}

func TestRequireActiveRole(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   Status
		expected role.Role
		want     error
	}{
		{name: "active role", status: Active, expected: role.Owner},
		{name: "stale role", status: Active, expected: role.Admin, want: domain.ErrForbidden},
		{name: "suspended", status: Suspended, expected: role.Owner, want: domain.ErrForbidden},
		{name: "removed", status: Removed, expected: role.Owner, want: domain.ErrForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entity := &Member{Role: role.Owner, Status: tc.status}
			if err := entity.RequireActiveRole(tc.expected); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestRequireInvitation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status Status
		want   error
	}{
		{name: "removed", status: Removed},
		{name: "active", status: Active, want: domain.ErrState},
		{name: "suspended", status: Suspended, want: domain.ErrState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entity := &Member{Status: tc.status}
			if err := entity.RequireInvitation(); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}
