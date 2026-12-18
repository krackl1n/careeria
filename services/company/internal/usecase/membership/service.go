package membership

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

type CompanyRepository interface {
	Lock(context.Context, uuid.UUID) (*company.Company, error)
	AdvanceVersion(context.Context, uuid.UUID, int64, time.Time) (int64, error)
}

type MemberRepository interface {
	ListActiveByIdentity(context.Context, uuid.UUID) ([]*member.Member, error)
	Create(ctx context.Context, entity *member.Member) error
	GetByID(ctx context.Context, companyID, id uuid.UUID) (*member.Member, error)
	GetByIdentity(ctx context.Context, companyID, identityID uuid.UUID) (*member.Member, error)
	Lock(ctx context.Context, companyID, id uuid.UUID) (*member.Member, error)
	Update(ctx context.Context, entity *member.Member, expected int64) error
	CountActiveOwners(ctx context.Context, companyID uuid.UUID) (int, error)
	List(
		ctx context.Context,
		companyID uuid.UUID,
		statuses []member.Status,
		limit int,
		cursor *readmodel.Cursor,
	) (readmodel.MemberPage, error)
}

type InvitationRepository interface {
	Create(ctx context.Context, entity *invitation.Invitation, requestID uuid.UUID, requestHash string) error
	GetByID(ctx context.Context, companyID, id uuid.UUID) (*invitation.Invitation, error)
	GetPendingByIdentity(ctx context.Context, companyID, identityID uuid.UUID) (*invitation.Invitation, error)
	Lock(ctx context.Context, companyID, id uuid.UUID) (*invitation.Invitation, error)
	Update(ctx context.Context, entity *invitation.Invitation, expected int64) error
	List(
		ctx context.Context,
		companyID uuid.UUID,
		statuses []invitation.Status,
		limit int,
		cursor *readmodel.Cursor,
	) (readmodel.InvitationPage, error)
}

type CreationRequestRepository interface {
	GetInvitation(ctx context.Context, requestID uuid.UUID) (uuid.UUID, string, error)
}

type AuditRepository interface {
	Create(
		ctx context.Context,
		id, companyID, actorID, subjectID uuid.UUID,
		action, reason string,
		occurredAt time.Time,
	) error
}

type OutboxRepository interface {
	Create(
		ctx context.Context,
		id, eventID, aggregateID uuid.UUID,
		aggregateType, eventType string,
		aggregateVersion int64,
		payload []byte,
		occurredAt time.Time,
	) error
}

type IdentityDirectory interface {
	RequireIdentity(context.Context, uuid.UUID) error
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

type RequestHasher interface{ Hash(...any) (string, error) }

type Service struct {
	identities   IdentityDirectory
	companies    CompanyRepository
	members      MemberRepository
	invitations  InvitationRepository
	receipts     CreationRequestRepository
	audit        AuditRepository
	outbox       OutboxRepository
	transactions TransactionManager
	authorizer   Authorizer
	clock        Clock
	ids          IDGenerator
	encoder      EventEncoder
	hasher       RequestHasher
}

func NewService(
	companies CompanyRepository,
	members MemberRepository,
	invitations InvitationRepository,
	receipts CreationRequestRepository,
	audit AuditRepository,
	outbox OutboxRepository,
	transactions TransactionManager,
	authorizer Authorizer,
	identities IdentityDirectory,
	clock Clock,
	ids IDGenerator,
	encoder EventEncoder,
	hasher RequestHasher,
) (*Service, error) {
	if companies == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "membership dependency companies is required", nil)
	}

	if members == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "membership dependency members is required", nil)
	}

	if invitations == nil {
		return nil, apperr.New(
			apperr.Internal,
			"company_dependency_missing",
			"membership dependency invitations is required",
			nil,
		)
	}

	if receipts == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "membership dependency receipts is required", nil)
	}

	if audit == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "membership dependency audit is required", nil)
	}

	if outbox == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "membership dependency outbox is required", nil)
	}

	if transactions == nil {
		return nil, apperr.New(
			apperr.Internal,
			"company_dependency_missing",
			"membership dependency transactions is required",
			nil,
		)
	}

	if identities == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "membership dependency identities is required", nil)
	}

	if authorizer == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "membership dependency authorizer is required", nil)
	}

	if clock == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "membership dependency clock is required", nil)
	}

	if ids == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "membership dependency ids is required", nil)
	}

	if encoder == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "membership dependency encoder is required", nil)
	}

	if hasher == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "membership dependency hasher is required", nil)
	}

	return &Service{
		identities:   identities,
		companies:    companies,
		members:      members,
		invitations:  invitations,
		receipts:     receipts,
		audit:        audit,
		outbox:       outbox,
		transactions: transactions,
		authorizer:   authorizer,
		clock:        clock,
		ids:          ids,
		encoder:      encoder,
		hasher:       hasher,
	}, nil
}
