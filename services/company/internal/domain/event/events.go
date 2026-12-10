package event

import (
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

type CompanyCreated struct {
	SchemaVersion   int       `json:"schema_version"`
	CompanyID       uuid.UUID `json:"company_id"`
	OwnerMemberID   uuid.UUID `json:"owner_member_id"`
	OwnerIdentityID uuid.UUID `json:"owner_identity_id"`
}

type CompanyUpdated struct {
	SchemaVersion int       `json:"schema_version"`
	CompanyID     uuid.UUID `json:"company_id"`
}

type CompanyBlocked struct {
	SchemaVersion int       `json:"schema_version"`
	CompanyID     uuid.UUID `json:"company_id"`
}

type CompanyUnblocked struct {
	SchemaVersion int       `json:"schema_version"`
	CompanyID     uuid.UUID `json:"company_id"`
}

type CompanyVerificationSubmitted struct {
	SchemaVersion int       `json:"schema_version"`
	CompanyID     uuid.UUID `json:"company_id"`
	RequestID     uuid.UUID `json:"request_id"`
	Ordinal       int64     `json:"ordinal"`
}

type CompanyVerificationDecided struct {
	SchemaVersion int                 `json:"schema_version"`
	CompanyID     uuid.UUID           `json:"company_id"`
	RequestID     uuid.UUID           `json:"request_id"`
	Status        verification.Status `json:"status"`
}

type CompanyVerificationInvalidated struct {
	SchemaVersion int                 `json:"schema_version"`
	CompanyID     uuid.UUID           `json:"company_id"`
	RequestID     uuid.UUID           `json:"request_id"`
	Status        verification.Status `json:"status"`
}

type InvitationCreated struct {
	SchemaVersion     int       `json:"schema_version"`
	CompanyID         uuid.UUID `json:"company_id"`
	InvitationID      uuid.UUID `json:"invitation_id"`
	InviteeIdentityID uuid.UUID `json:"invitee_identity_id"`
	ProposedRole      role.Role `json:"proposed_role"`
	ExpiresAt         time.Time `json:"expires_at"`
}

type InvitationClosed struct {
	SchemaVersion int               `json:"schema_version"`
	CompanyID     uuid.UUID         `json:"company_id"`
	InvitationID  uuid.UUID         `json:"invitation_id"`
	Status        invitation.Status `json:"status"`
}

type MemberActivated struct {
	SchemaVersion int           `json:"schema_version"`
	CompanyID     uuid.UUID     `json:"company_id"`
	MemberID      uuid.UUID     `json:"member_id"`
	IdentityID    uuid.UUID     `json:"identity_id"`
	Role          role.Role     `json:"role"`
	Status        member.Status `json:"status"`
}

type MemberRoleChanged struct {
	SchemaVersion int           `json:"schema_version"`
	CompanyID     uuid.UUID     `json:"company_id"`
	MemberID      uuid.UUID     `json:"member_id"`
	IdentityID    uuid.UUID     `json:"identity_id"`
	Role          role.Role     `json:"role"`
	Status        member.Status `json:"status"`
}

type MemberSuspended struct {
	SchemaVersion int           `json:"schema_version"`
	CompanyID     uuid.UUID     `json:"company_id"`
	MemberID      uuid.UUID     `json:"member_id"`
	IdentityID    uuid.UUID     `json:"identity_id"`
	Role          role.Role     `json:"role"`
	Status        member.Status `json:"status"`
}

type MemberRestored struct {
	SchemaVersion int           `json:"schema_version"`
	CompanyID     uuid.UUID     `json:"company_id"`
	MemberID      uuid.UUID     `json:"member_id"`
	IdentityID    uuid.UUID     `json:"identity_id"`
	Role          role.Role     `json:"role"`
	Status        member.Status `json:"status"`
}

type MemberRemoved struct {
	SchemaVersion int           `json:"schema_version"`
	CompanyID     uuid.UUID     `json:"company_id"`
	MemberID      uuid.UUID     `json:"member_id"`
	IdentityID    uuid.UUID     `json:"identity_id"`
	Role          role.Role     `json:"role"`
	Status        member.Status `json:"status"`
}
