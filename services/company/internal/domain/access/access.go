package access

import (
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
)

type Action string

const (
	CreateCompany      Action = "company.create"
	ReadCompany        Action = "company.read"
	UpdateCompany      Action = "company.update"
	SubmitVerification Action = "company.verification.submit"
	DecideVerification Action = "company.verification.decide"
	ReadVerification   Action = "company.verification.read"
	BlockCompany       Action = "company.block"
	UnblockCompany     Action = "company.unblock"
	InviteMember       Action = "company.member.invite"
	ReadInvitation     Action = "company.invitation.read"
	RevokeInvitation   Action = "company.invitation.revoke"
	ChangeRole         Action = "company.member.change_role"
	GrantOwnership     Action = "company.member.grant_ownership"
	SuspendMember      Action = "company.member.suspend"
	RestoreMember      Action = "company.member.restore"
	RemoveMember       Action = "company.member.remove"
	ReadMembers        Action = "company.members.read"
	ReadInvitations    Action = "company.invitations.read"
)

const ExpireInvitations Action = "company.invitations.expire"

type Scope uint8

const (
	Membership Scope = iota + 1
	Platform
)

type Grant struct {
	Scope Scope
	Role  role.Role
}

func (g Grant) RequirePlatform() error {
	if g.Scope != Platform {
		return fmt.Errorf("%w: a platform permission is required", domain.ErrForbidden)
	}

	return nil
}

func (g Grant) RequireMember(current *company.Company, actor *member.Member, identityID uuid.UUID) error {
	if g.Scope != Membership || !g.Role.Valid() {
		return fmt.Errorf("%w: an explicit membership permission is required", domain.ErrForbidden)
	}

	if current == nil || actor == nil || actor.CompanyID != current.ID || actor.IdentityID != identityID || identityID == uuid.Nil {
		return fmt.Errorf("%w: permission does not match local membership", domain.ErrForbidden)
	}

	if err := current.RequireActive(); err != nil {
		return err
	}

	return actor.RequireActiveRole(g.Role)
}

func (g Grant) RequireAccess(current *company.Company, actor *member.Member, identityID uuid.UUID) error {
	if g.Scope == Platform {
		return g.RequirePlatform()
	}

	return g.RequireMember(current, actor, identityID)
}
