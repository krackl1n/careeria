package company

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) GetVerificationRequest(ctx context.Context, actorID, companyID uuid.UUID, requestID uuid.UUID) (*verification.Request, int64, error) {
	if actorID == uuid.Nil {
		return nil, 0, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	grant, err := s.authorizer.Authorize(ctx, actorID, companyID, access.ReadVerification)
	if err != nil {
		return nil, 0, apperr.Authorization("authorize ReadVerification", err)
	}

	var result *verification.Request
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
		result, err = s.verifications.GetByID(tx, companyID, requestID)
		version = current.Version
		return apperr.Persistence("read verification", err)
	})
	if err != nil {
		return nil, 0, apperr.Persistence("GetVerificationRequest transaction", err)
	}

	return result, version, nil
}
