package readmodel

import (
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

type Cursor struct {
	Time time.Time
	ID   uuid.UUID
}

type MemberPage struct {
	Members []*member.Member
	Next    *Cursor
}

type InvitationPage struct {
	Invitations []*invitation.Invitation
	Next        *Cursor
}

type VerificationPage struct {
	Requests    []*verification.Request
	NextOrdinal int64
}
