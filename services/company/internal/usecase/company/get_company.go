package company

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) GetCompany(ctx context.Context, actorID, companyID uuid.UUID) (readmodel.Company, error) {
	if actorID == uuid.Nil {
		return readmodel.Company{}, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	grant, err := s.authorizer.Authorize(ctx, actorID, companyID, access.ReadCompany)
	if err != nil {
		return readmodel.Company{}, apperr.Authorization("authorize ReadCompany", err)
	}

	var result readmodel.Company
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
		result, err = s.view.GetByID(tx, companyID)
		return apperr.Persistence("read company projection", err)
	})
	if err != nil {
		return readmodel.Company{}, apperr.Persistence("get company transaction", err)
	}

	return result, nil
}
