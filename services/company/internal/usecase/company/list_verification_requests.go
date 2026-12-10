package company

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) ListVerificationRequests(
	ctx context.Context,
	actorID, companyID uuid.UUID,
	statuses []verification.Status,
	limit int,
	beforeOrdinal int64,
) (readmodel.VerificationPage, int64, error) {
	if actorID == uuid.Nil {
		return readmodel.VerificationPage{}, 0, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	grant, err := s.authorizer.Authorize(ctx, actorID, companyID, access.ReadVerification)
	if err != nil {
		return readmodel.VerificationPage{}, 0, apperr.Authorization("authorize ReadVerification", err)
	}

	var result readmodel.VerificationPage
	var version int64
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.companies.Lock(tx, companyID)
		if err != nil {
			return apperr.Persistence("lock company", err)
		}
		actor, err := s.members.GetByIdentity(tx, companyID, actorID)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return apperr.Persistence("read local actor membership", err)
		}
		if err := grant.RequireAccess(current, actor, actorID); err != nil {
			return apperr.Domain("check current company access", err)
		}
		result, err = s.verifications.List(tx, companyID, statuses, limit, beforeOrdinal)
		version = current.Version
		return apperr.Persistence("read verification", err)
	})
	if err != nil {
		return readmodel.VerificationPage{}, 0, apperr.Persistence("ListVerificationRequests transaction", err)
	}

	return result, version, nil
}
