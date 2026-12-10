package company

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

type CompanyRepository interface {
	Create(ctx context.Context, entity *company.Company, requestID uuid.UUID, requestHash string) error
	Lock(ctx context.Context, id uuid.UUID) (*company.Company, error)
	Update(ctx context.Context, entity *company.Company, expected int64) error
	AdvanceVersion(ctx context.Context, id uuid.UUID, expected int64, now time.Time) (int64, error)
}

type MemberRepository interface {
	Create(context.Context, *member.Member) error
	GetByIdentity(context.Context, uuid.UUID, uuid.UUID) (*member.Member, error)
}

type VerificationRepository interface {
	Create(ctx context.Context, entity *verification.Request, requestID uuid.UUID, requestHash string) error
	GetByID(ctx context.Context, companyID, id uuid.UUID) (*verification.Request, error)
	GetLatest(ctx context.Context, companyID uuid.UUID) (*verification.Request, error)
	Lock(ctx context.Context, companyID, id uuid.UUID) (*verification.Request, error)
	Update(ctx context.Context, entity *verification.Request, expected int64) error
	List(
		ctx context.Context,
		companyID uuid.UUID,
		statuses []verification.Status,
		limit int,
		beforeOrdinal int64,
	) (readmodel.VerificationPage, error)
}

type CreationRequestRepository interface {
	GetCompany(ctx context.Context, requestID uuid.UUID) (uuid.UUID, string, error)
	GetVerification(ctx context.Context, requestID uuid.UUID) (uuid.UUID, string, error)
}

type CompanyViewRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (readmodel.Company, error)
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
	companies     CompanyRepository
	members       MemberRepository
	verifications VerificationRepository
	receipts      CreationRequestRepository
	view          CompanyViewRepository
	audit         AuditRepository
	outbox        OutboxRepository
	transactions  TransactionManager
	authorizer    Authorizer
	clock         Clock
	ids           IDGenerator
	encoder       EventEncoder
	hasher        RequestHasher
}

func NewService(
	companies CompanyRepository,
	members MemberRepository,
	verifications VerificationRepository,
	receipts CreationRequestRepository,
	view CompanyViewRepository,
	audit AuditRepository,
	outbox OutboxRepository,
	transactions TransactionManager,
	authorizer Authorizer,
	clock Clock,
	ids IDGenerator,
	encoder EventEncoder,
	hasher RequestHasher,
) (*Service, error) {
	if companies == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "company dependency companies is required", nil)
	}

	if members == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "company dependency members is required", nil)
	}

	if verifications == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "company dependency verifications is required", nil)
	}

	if receipts == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "company dependency receipts is required", nil)
	}

	if view == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "company dependency view is required", nil)
	}

	if audit == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "company dependency audit is required", nil)
	}

	if outbox == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "company dependency outbox is required", nil)
	}

	if transactions == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "company dependency transactions is required", nil)
	}

	if authorizer == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "company dependency authorizer is required", nil)
	}

	if clock == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "company dependency clock is required", nil)
	}

	if ids == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "company dependency ids is required", nil)
	}

	if encoder == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "company dependency encoder is required", nil)
	}

	if hasher == nil {
		return nil, apperr.New(apperr.Internal, "company_dependency_missing", "company dependency hasher is required", nil)
	}

	return &Service{
		companies:     companies,
		members:       members,
		verifications: verifications,
		receipts:      receipts,
		view:          view,
		audit:         audit,
		outbox:        outbox,
		transactions:  transactions,
		authorizer:    authorizer,
		clock:         clock,
		ids:           ids,
		encoder:       encoder,
		hasher:        hasher,
	}, nil
}
