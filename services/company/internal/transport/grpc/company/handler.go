package company

import (
	"context"
	"errors"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

type Service interface {
	CreateCompany(ctx context.Context, actorID, requestID uuid.UUID, profile company.Profile) (readmodel.Company, *member.Member, error)
	GetCompany(ctx context.Context, actorID, companyID uuid.UUID) (readmodel.Company, error)
	UpdateCompany(ctx context.Context, actorID, companyID uuid.UUID, expectedCompany int64, profile company.Profile) (readmodel.Company, error)
	SubmitVerification(ctx context.Context, actorID, companyID, requestID uuid.UUID, expectedCompany int64) (*verification.Request, int64, error)
	DecideVerification(
		ctx context.Context,
		actorID, companyID, requestID uuid.UUID,
		expectedCompany, expectedRequest int64,
		decision verification.Decision,
		reason string,
	) (*verification.Request, int64, error)
	BlockCompany(ctx context.Context, actorID, companyID uuid.UUID, expectedCompany int64, reason string) (readmodel.Company, error)
	UnblockCompany(ctx context.Context, actorID, companyID uuid.UUID, expectedCompany int64, reason string) (readmodel.Company, error)
	GetVerificationRequest(ctx context.Context, actorID, companyID uuid.UUID, requestID uuid.UUID) (*verification.Request, int64, error)
	ListVerificationRequests(
		ctx context.Context,
		actorID, companyID uuid.UUID,
		statuses []verification.Status,
		limit int,
		beforeOrdinal int64,
	) (readmodel.VerificationPage, int64, error)
}

type Handler struct {
	pb.UnimplementedCompanyServiceServer
	service Service
}

func NewHandler(service Service) (*Handler, error) {
	if service == nil {
		return nil, errors.New("company service is required")
	}

	return &Handler{service: service}, nil
}
