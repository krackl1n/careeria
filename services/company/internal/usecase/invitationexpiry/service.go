package invitationexpiry

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

type CompanyRepository interface {
	LockWithExpiredInvitations(context.Context, time.Time, int) ([]*company.Company, error)
	AdvanceVersions(context.Context, []*company.Company, time.Time) error
}

type InvitationRepository interface {
	LockExpired(context.Context, []uuid.UUID, time.Time, int) ([]*invitation.Invitation, error)
	UpdateMany(context.Context, []*invitation.Invitation) error
}

type AuditRepository interface {
	CreateMany(context.Context, []uuid.UUID, []uuid.UUID, []uuid.UUID, uuid.UUID, string, time.Time) error
}

type OutboxRepository interface {
	CreateMany(
		context.Context,
		[]uuid.UUID,
		[]uuid.UUID,
		[]uuid.UUID,
		string,
		string,
		[]int64,
		[][]byte,
		time.Time,
	) error
}

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type Authorizer interface {
	Authorize(context.Context, uuid.UUID, uuid.UUID, access.Action) (access.Grant, error)
}

type Clock interface{ Now() time.Time }

type IDGenerator interface{ New() uuid.UUID }

type EventEncoder interface{ Encode(any) ([]byte, error) }

type Service struct {
	companies    CompanyRepository
	invitations  InvitationRepository
	audit        AuditRepository
	outbox       OutboxRepository
	transactions TransactionManager
	authorizer   Authorizer
	clock        Clock
	ids          IDGenerator
	encoder      EventEncoder
}

func NewService(
	companies CompanyRepository,
	invitations InvitationRepository,
	audit AuditRepository,
	outbox OutboxRepository,
	transactions TransactionManager,
	authorizer Authorizer,
	clock Clock,
	ids IDGenerator,
	encoder EventEncoder,
) (*Service, error) {
	if companies == nil {
		return nil, apperr.New(
			apperr.Internal,
			"company_dependency_missing",
			"invitation expiry dependency companies is required",
			nil,
		)
	}

	if invitations == nil {
		return nil, apperr.New(
			apperr.Internal,
			"company_dependency_missing",
			"invitation expiry dependency invitations is required",
			nil,
		)
	}

	if audit == nil {
		return nil, apperr.New(
			apperr.Internal,
			"company_dependency_missing",
			"invitation expiry dependency audit is required",
			nil,
		)
	}

	if outbox == nil {
		return nil, apperr.New(
			apperr.Internal,
			"company_dependency_missing",
			"invitation expiry dependency outbox is required",
			nil,
		)
	}

	if transactions == nil {
		return nil, apperr.New(
			apperr.Internal,
			"company_dependency_missing",
			"invitation expiry dependency transactions is required",
			nil,
		)
	}

	if authorizer == nil {
		return nil, apperr.New(
			apperr.Internal,
			"company_dependency_missing",
			"invitation expiry dependency authorizer is required",
			nil,
		)
	}

	if clock == nil {
		return nil, apperr.New(
			apperr.Internal,
			"company_dependency_missing",
			"invitation expiry dependency clock is required",
			nil,
		)
	}

	if ids == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "invitation expiry dependency ids is required", nil)
	}

	if encoder == nil {
		return nil, apperr.New(
			apperr.Internal,
			"company_dependency_missing",
			"invitation expiry dependency encoder is required",
			nil,
		)
	}

	return &Service{
		companies:    companies,
		invitations:  invitations,
		audit:        audit,
		outbox:       outbox,
		transactions: transactions,
		authorizer:   authorizer,
		clock:        clock,
		ids:          ids,
		encoder:      encoder,
	}, nil
}
