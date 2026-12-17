package repository_test

import (
	"testing"

	"github.com/google/uuid"

	companydomain "github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func TestServiceChangeRole(t *testing.T) {
	for _, tc := range []struct {
		name   string
		setup  func(*testing.T, *services, *companydomain.Company, *member.Member) *member.Member
		want   apperr.Kind
		status member.Status
		role   role.Role
	}{
		{name: "role changed", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = s.db.member(t, c, role.Recruiter)

			return target
		}, want: "", status: member.Active, role: role.Admin},
		{name: "last owner protected", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = owner

			return target
		}, want: apperr.FailedPrecondition, status: member.Active, role: role.Owner},
		{name: "cannot grant owner through change role", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = s.db.member(t, c, role.Admin)

			return target
		}, want: apperr.FailedPrecondition, status: member.Active, role: role.Admin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, owner := s.create(t)
			c := created.Company
			target := tc.setup(t, s, c, owner)
			version := s.companyVersion(t, c.ID)
			nextRole := role.Admin
			if tc.name == "cannot grant owner through change role" {
				nextRole = role.Owner
			}
			got, gotVersion, err := s.membership.ChangeRole(t.Context(), s.db.actor, c.ID, target.ID, version, target.Version, nextRole)
			requireKind(t, err, tc.want)
			current, err := s.db.members.GetByID(t.Context(), c.ID, target.ID)
			if err != nil {
				t.Fatal(err)
			}
			if current.Status != tc.status || current.Role != tc.role {
				t.Fatalf("unexpected member %+v", current)
			}
			if tc.want == "" {
				if got.ID != target.ID || gotVersion != version+1 {
					t.Fatal("member or company version lost")
				}
			} else if s.companyVersion(t, c.ID) != version {
				t.Fatal("failed command advanced guard")
			}
		})
	}
}

func TestServiceGrantOwnership(t *testing.T) {
	for _, tc := range []struct {
		name   string
		setup  func(*testing.T, *services, *companydomain.Company, *member.Member) *member.Member
		want   apperr.Kind
		status member.Status
		role   role.Role
	}{
		{name: "ownership granted", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = s.db.member(t, c, role.Admin)

			return target
		}, want: "", status: member.Active, role: role.Owner},
		{name: "already owner", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = owner

			return target
		}, want: apperr.FailedPrecondition, status: member.Active, role: role.Owner},
		{name: "suspended cannot become owner", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = s.db.member(t, c, role.Admin)
			if err := target.Suspend(1, s.clock.now); err != nil {
				t.Fatal(err)
			}
			if err := s.db.members.Update(t.Context(), target, 1); err != nil {
				t.Fatal(err)
			}
			return target
		}, want: apperr.FailedPrecondition, status: member.Suspended, role: role.Admin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, owner := s.create(t)
			c := created.Company
			target := tc.setup(t, s, c, owner)
			version := s.companyVersion(t, c.ID)

			got, gotVersion, err := s.membership.GrantOwnership(t.Context(), s.db.actor, c.ID, target.ID, version, target.Version)
			requireKind(t, err, tc.want)
			current, err := s.db.members.GetByID(t.Context(), c.ID, target.ID)
			if err != nil {
				t.Fatal(err)
			}
			if current.Status != tc.status || current.Role != tc.role {
				t.Fatalf("unexpected member %+v", current)
			}
			if tc.want == "" {
				if got.ID != target.ID || gotVersion != version+1 {
					t.Fatal("member or company version lost")
				}
			} else if s.companyVersion(t, c.ID) != version {
				t.Fatal("failed command advanced guard")
			}
		})
	}
}

func TestServiceSuspendMember(t *testing.T) {
	for _, tc := range []struct {
		name   string
		setup  func(*testing.T, *services, *companydomain.Company, *member.Member) *member.Member
		want   apperr.Kind
		status member.Status
		role   role.Role
	}{
		{name: "recruiter suspended", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = s.db.member(t, c, role.Recruiter)

			return target
		}, want: "", status: member.Suspended, role: role.Recruiter},
		{name: "last owner protected", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = owner

			return target
		}, want: apperr.FailedPrecondition, status: member.Active, role: role.Owner},
		{name: "another active owner exists", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = owner
			addOwner(t, s, c.ID)
			return target
		}, want: "", status: member.Suspended, role: role.Owner},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, owner := s.create(t)
			c := created.Company
			target := tc.setup(t, s, c, owner)
			version := s.companyVersion(t, c.ID)

			got, gotVersion, err := s.membership.SuspendMember(t.Context(), s.db.actor, c.ID, target.ID, version, target.Version, "review")
			requireKind(t, err, tc.want)
			current, err := s.db.members.GetByID(t.Context(), c.ID, target.ID)
			if err != nil {
				t.Fatal(err)
			}
			if current.Status != tc.status || current.Role != tc.role {
				t.Fatalf("unexpected member %+v", current)
			}
			if tc.want == "" {
				if got.ID != target.ID || gotVersion != version+1 {
					t.Fatal("member or company version lost")
				}
			} else if s.companyVersion(t, c.ID) != version {
				t.Fatal("failed command advanced guard")
			}
		})
	}
}

func TestServiceRestoreMember(t *testing.T) {
	for _, tc := range []struct {
		name   string
		setup  func(*testing.T, *services, *companydomain.Company, *member.Member) *member.Member
		want   apperr.Kind
		status member.Status
		role   role.Role
	}{
		{name: "suspended restored with role", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = s.db.member(t, c, role.Admin)
			if err := target.Suspend(1, s.clock.now); err != nil {
				t.Fatal(err)
			}
			if err := s.db.members.Update(t.Context(), target, 1); err != nil {
				t.Fatal(err)
			}
			return target
		}, want: "", status: member.Active, role: role.Admin},
		{name: "removed requires invitation", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = s.db.member(t, c, role.Admin)
			if err := target.Remove(1, s.clock.now); err != nil {
				t.Fatal(err)
			}
			if err := s.db.members.Update(t.Context(), target, 1); err != nil {
				t.Fatal(err)
			}
			return target
		}, want: apperr.FailedPrecondition, status: member.Removed, role: role.Admin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, owner := s.create(t)
			c := created.Company
			target := tc.setup(t, s, c, owner)
			version := s.companyVersion(t, c.ID)

			got, gotVersion, err := s.membership.RestoreMember(t.Context(), s.db.actor, c.ID, target.ID, version, target.Version)
			requireKind(t, err, tc.want)
			current, err := s.db.members.GetByID(t.Context(), c.ID, target.ID)
			if err != nil {
				t.Fatal(err)
			}
			if current.Status != tc.status || current.Role != tc.role {
				t.Fatalf("unexpected member %+v", current)
			}
			if tc.want == "" {
				if got.ID != target.ID || gotVersion != version+1 {
					t.Fatal("member or company version lost")
				}
			} else if s.companyVersion(t, c.ID) != version {
				t.Fatal("failed command advanced guard")
			}
		})
	}
}

func TestServiceRemoveMember(t *testing.T) {
	for _, tc := range []struct {
		name   string
		setup  func(*testing.T, *services, *companydomain.Company, *member.Member) *member.Member
		want   apperr.Kind
		status member.Status
		role   role.Role
	}{
		{name: "recruiter removed", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = s.db.member(t, c, role.Recruiter)

			return target
		}, want: "", status: member.Removed, role: role.Recruiter},
		{name: "last owner protected", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = owner

			return target
		}, want: apperr.FailedPrecondition, status: member.Active, role: role.Owner},
		{name: "another owner exists", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = owner
			addOwner(t, s, c.ID)
			return target
		}, want: "", status: member.Removed, role: role.Owner},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, owner := s.create(t)
			c := created.Company
			target := tc.setup(t, s, c, owner)
			version := s.companyVersion(t, c.ID)

			got, gotVersion, err := s.membership.RemoveMember(t.Context(), s.db.actor, c.ID, target.ID, version, target.Version, "remove")
			requireKind(t, err, tc.want)
			current, err := s.db.members.GetByID(t.Context(), c.ID, target.ID)
			if err != nil {
				t.Fatal(err)
			}
			if current.Status != tc.status || current.Role != tc.role {
				t.Fatalf("unexpected member %+v", current)
			}
			if tc.want == "" {
				if got.ID != target.ID || gotVersion != version+1 {
					t.Fatal("member or company version lost")
				}
			} else if s.companyVersion(t, c.ID) != version {
				t.Fatal("failed command advanced guard")
			}
		})
	}
}

func TestServiceLeaveCompany(t *testing.T) {
	for _, tc := range []struct {
		name   string
		setup  func(*testing.T, *services, *companydomain.Company, *member.Member) *member.Member
		want   apperr.Kind
		status member.Status
		role   role.Role
	}{
		{name: "own membership removed", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = s.db.member(t, c, role.Recruiter)

			return target
		}, want: "", status: member.Removed, role: role.Recruiter},
		{name: "last owner protected", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = owner

			return target
		}, want: apperr.FailedPrecondition, status: member.Active, role: role.Owner},
		{name: "suspended member leaves", setup: func(t *testing.T, s *services, c *companydomain.Company, owner *member.Member) *member.Member {
			var target *member.Member
			target = s.db.member(t, c, role.Admin)
			if err := target.Suspend(1, s.clock.now); err != nil {
				t.Fatal(err)
			}
			if err := s.db.members.Update(t.Context(), target, 1); err != nil {
				t.Fatal(err)
			}
			return target
		}, want: "", status: member.Removed, role: role.Admin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, owner := s.create(t)
			c := created.Company
			target := tc.setup(t, s, c, owner)
			version := s.companyVersion(t, c.ID)
			actorID := target.IdentityID
			got, gotVersion, err := s.membership.LeaveCompany(t.Context(), actorID, c.ID, version, target.Version, "leave")
			requireKind(t, err, tc.want)
			current, err := s.db.members.GetByID(t.Context(), c.ID, target.ID)
			if err != nil {
				t.Fatal(err)
			}
			if current.Status != tc.status || current.Role != tc.role {
				t.Fatalf("unexpected member %+v", current)
			}
			if tc.want == "" {
				if got.ID != target.ID || gotVersion != version+1 {
					t.Fatal("member or company version lost")
				}
			} else if s.companyVersion(t, c.ID) != version {
				t.Fatal("failed command advanced guard")
			}
		})
	}
}

func TestServiceMemberChangeRejectsStaleVersion(t *testing.T) {
	for _, tc := range []struct {
		name           string
		companyVersion int64
		memberVersion  int64
	}{
		{name: "stale company", companyVersion: 2, memberVersion: 1},
		{name: "stale member", companyVersion: 1, memberVersion: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			target := s.db.member(t, c, role.Recruiter)
			_, _, err := s.membership.ChangeRole(t.Context(), s.db.actor, c.ID, target.ID, tc.companyVersion, tc.memberVersion, role.Admin)
			requireKind(t, err, apperr.Aborted)
			if _, err := s.db.members.GetByID(t.Context(), uuid.New(), target.ID); err == nil {
				t.Fatal("member leaked across company scope")
			}
		})
	}
}
