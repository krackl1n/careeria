package openfga

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/authz"
	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
)

type checkStub struct {
	calls         []authz.Access
	err           error
	allowPlatform bool
}

func (s *checkStub) Require(_ context.Context, input authz.Access) error {
	s.calls = append(s.calls, input)
	if s.err != nil {
		return s.err
	}

	if input.Resource.Type == "platform" && !s.allowPlatform {
		return authz.ErrDenied
	}

	return nil
}

type membersStub struct {
	entity *member.Member
	err    error
}

func (s membersStub) GetByIdentity(context.Context, uuid.UUID, uuid.UUID) (*member.Member, error) {
	return s.entity, s.err
}

func policy() Policy {
	membership := Rule{Permission: "manage", Roles: []string{string(role.Owner)}}
	platform := Rule{PlatformPermission: "manage_platform"}
	return Policy{
		PlatformID:         "careeria",
		PlatformTenantID:   "platform",
		CreateCompany:      platform,
		ReadCompany:        Rule{Permission: "read", PlatformPermission: "read_company", Roles: []string{string(role.Owner)}},
		UpdateCompany:      membership,
		SubmitVerification: membership,
		DecideVerification: platform,
		ReadVerification:   membership,
		BlockCompany:       platform,
		UnblockCompany:     platform,
		InviteMember:       membership,
		ReadInvitation:     membership,
		RevokeInvitation:   membership,
		ChangeRole:         membership,
		GrantOwnership:     membership,
		SuspendMember:      membership,
		RestoreMember:      membership,
		RemoveMember:       membership,
		ReadMembers:        membership,
		ReadInvitations:    membership,
		ExpireInvitations:  platform,
	}
}

func TestAuthorize(t *testing.T) {
	for _, tc := range []struct {
		name          string
		action        access.Action
		role          role.Role
		status        member.Status
		allowPlatform bool
		err           error
		missing       bool
		want          error
		scope         access.Scope
		calls         int
	}{
		{
			name:          "platform creator",
			action:        access.CreateCompany,
			allowPlatform: true,
			scope:         access.Platform,
			calls:         1,
		},
		{
			name:   "platform permission denied",
			action: access.CreateCompany,
			want:   domain.ErrForbidden,
			calls:  1,
		},
		{
			name:   "active owner",
			action: access.UpdateCompany,
			role:   role.Owner,
			status: member.Active,
			scope:  access.Membership,
			calls:  1,
		},
		{
			name:   "local role rejects stale FGA grant",
			action: access.UpdateCompany,
			role:   role.Recruiter,
			status: member.Active,
			want:   domain.ErrForbidden,
		},
		{
			name:   "inactive membership rejects stale FGA grant",
			action: access.UpdateCompany,
			role:   role.Owner,
			status: member.Suspended,
			want:   domain.ErrForbidden,
		},
		{name: "missing membership", action: access.UpdateCompany, missing: true, want: domain.ErrForbidden},
		{
			name:          "platform reader",
			action:        access.ReadCompany,
			allowPlatform: true,
			scope:         access.Platform,
			calls:         1,
		},
		{
			name:   "member reader after platform denial",
			action: access.ReadCompany,
			role:   role.Owner,
			status: member.Active,
			scope:  access.Membership,
			calls:  2,
		},
		{name: "unknown action", action: "company.unknown", want: domain.ErrForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actor, companyID := uuid.New(), uuid.New()
			client := &checkStub{allowPlatform: tc.allowPlatform, err: tc.err}
			members := membersStub{entity: &member.Member{CompanyID: companyID, IdentityID: actor, Role: tc.role, Status: tc.status}}
			if tc.missing {
				members.err = domain.ErrNotFound
				members.entity = nil
			}
			authorizer, err := NewAuthorizer(client, members, policy())
			if err != nil {
				t.Fatal(err)
			}
			grant, err := authorizer.Authorize(t.Context(), actor, companyID, tc.action)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
			if tc.want == nil && (grant.Scope != tc.scope || (grant.Scope == access.Membership && grant.Role != tc.role)) {
				t.Fatalf("grant=%+v", grant)
			}
			if len(client.calls) != tc.calls {
				t.Fatalf("OpenFGA calls=%d, want %d", len(client.calls), tc.calls)
			}
			for _, call := range client.calls {
				if call.Resource.Type == "company" {
					if len(call.ContextualTuples) != 1 || call.ContextualTuples[0].Subject.ID != actor.String() || call.ContextualTuples[0].Object.ID != companyID.String() || call.ContextualTuples[0].Relation != strings.ToLower(string(tc.role)) {
						t.Fatalf("current membership was not scoped correctly: %+v", call.ContextualTuples)
					}
				}
				if call.Actor.ID != actor.String() || call.Consistency != authz.ConsistencyHigherConsistency {
					t.Fatalf("wrong access %+v", call)
				}
			}
		})
	}
}

func TestAuthorizeDependencyFailure(t *testing.T) {
	for _, action := range []access.Action{access.CreateCompany, access.UpdateCompany} {
		t.Run(string(action), func(t *testing.T) {
			offline := errors.New("OpenFGA offline")
			client := &checkStub{err: offline}
			authorizer, err := NewAuthorizer(client, membersStub{entity: &member.Member{Role: role.Owner, Status: member.Active}}, policy())
			if err != nil {
				t.Fatal(err)
			}
			_, err = authorizer.Authorize(t.Context(), uuid.New(), uuid.New(), action)
			if !errors.Is(err, offline) || errors.Is(err, domain.ErrForbidden) {
				t.Fatalf("dependency failure was not preserved: %v", err)
			}
		})
	}
}
