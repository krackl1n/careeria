package openfga

import (
	"fmt"
	"strings"

	"github.com/krackl1n/careeria/services/company/internal/domain/role"
)

type Rule struct {
	Permission         string
	PlatformPermission string
	Roles              []string
}

func (r Rule) Validate() error {
	if strings.TrimSpace(r.Permission) == "" && strings.TrimSpace(r.PlatformPermission) == "" {
		return fmt.Errorf("a membership or platform permission is required")
	}
	for _, value := range []string{r.Permission, r.PlatformPermission} {
		if value != "" && (strings.TrimSpace(value) != value || strings.ContainsAny(value, ":# \t\n")) {
			return fmt.Errorf("invalid authorization permission")
		}
	}

	if r.Permission != "" && len(r.Roles) == 0 {
		return fmt.Errorf("local roles are required for a membership permission")
	}
	for _, value := range r.Roles {
		if !role.Role(value).Valid() {
			return fmt.Errorf("invalid local authorization role %q", value)
		}
	}

	return nil
}

type Policy struct {
	PlatformID         string
	PlatformTenantID   string
	CreateCompany      Rule
	ReadCompany        Rule
	UpdateCompany      Rule
	SubmitVerification Rule
	DecideVerification Rule
	ReadVerification   Rule
	BlockCompany       Rule
	UnblockCompany     Rule
	InviteMember       Rule
	ReadInvitation     Rule
	RevokeInvitation   Rule
	ChangeRole         Rule
	GrantOwnership     Rule
	SuspendMember      Rule
	RestoreMember      Rule
	RemoveMember       Rule
	ReadMembers        Rule
	ReadInvitations    Rule
	ExpireInvitations  Rule
}

func (c Policy) Validate() error {
	if strings.TrimSpace(c.PlatformID) == "" || strings.TrimSpace(c.PlatformTenantID) == "" {
		return fmt.Errorf("platform resource and tenant IDs are required")
	}

	if err := c.CreateCompany.Validate(); err != nil {
		return fmt.Errorf("validate company.create permission: %w", err)
	}

	if err := c.ReadCompany.Validate(); err != nil {
		return fmt.Errorf("validate company.read permission: %w", err)
	}

	if err := c.UpdateCompany.Validate(); err != nil {
		return fmt.Errorf("validate company.update permission: %w", err)
	}

	if err := c.SubmitVerification.Validate(); err != nil {
		return fmt.Errorf("validate company.verification.submit permission: %w", err)
	}

	if err := c.DecideVerification.Validate(); err != nil {
		return fmt.Errorf("validate company.verification.decide permission: %w", err)
	}

	if err := c.ReadVerification.Validate(); err != nil {
		return fmt.Errorf("validate company.verification.read permission: %w", err)
	}

	if err := c.BlockCompany.Validate(); err != nil {
		return fmt.Errorf("validate company.block permission: %w", err)
	}

	if err := c.UnblockCompany.Validate(); err != nil {
		return fmt.Errorf("validate company.unblock permission: %w", err)
	}

	if err := c.InviteMember.Validate(); err != nil {
		return fmt.Errorf("validate company.member.invite permission: %w", err)
	}

	if err := c.ReadInvitation.Validate(); err != nil {
		return fmt.Errorf("validate company.invitation.read permission: %w", err)
	}

	if err := c.RevokeInvitation.Validate(); err != nil {
		return fmt.Errorf("validate company.invitation.revoke permission: %w", err)
	}

	if err := c.ChangeRole.Validate(); err != nil {
		return fmt.Errorf("validate company.member.change_role permission: %w", err)
	}

	if err := c.GrantOwnership.Validate(); err != nil {
		return fmt.Errorf("validate company.member.grant_ownership permission: %w", err)
	}

	if err := c.SuspendMember.Validate(); err != nil {
		return fmt.Errorf("validate company.member.suspend permission: %w", err)
	}

	if err := c.RestoreMember.Validate(); err != nil {
		return fmt.Errorf("validate company.member.restore permission: %w", err)
	}

	if err := c.RemoveMember.Validate(); err != nil {
		return fmt.Errorf("validate company.member.remove permission: %w", err)
	}

	if err := c.ReadMembers.Validate(); err != nil {
		return fmt.Errorf("validate company.members.read permission: %w", err)
	}

	if err := c.ReadInvitations.Validate(); err != nil {
		return fmt.Errorf("validate company.invitations.read permission: %w", err)
	}

	if err := c.ExpireInvitations.Validate(); err != nil {
		return fmt.Errorf("validate company.invitations.expire permission: %w", err)
	}

	return nil
}
