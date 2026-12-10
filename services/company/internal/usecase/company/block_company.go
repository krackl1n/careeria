package company

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/event"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) BlockCompany(ctx context.Context, actorID, companyID uuid.UUID, expectedCompany int64, reason string) (readmodel.Company, error) {
	if actorID == uuid.Nil {
		return readmodel.Company{}, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	grant, err := s.authorizer.Authorize(ctx, actorID, companyID, access.BlockCompany)
	if err != nil {
		return readmodel.Company{}, apperr.Authorization("authorize BlockCompany", err)
	}

	if err := grant.RequirePlatform(); err != nil {
		return readmodel.Company{}, apperr.Domain("check platform permission", err)
	}

	var result readmodel.Company
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.companies.Lock(tx, companyID)
		if err != nil {
			return apperr.Persistence("lock company", err)
		}
		if err := current.ExpectVersion(expectedCompany); err != nil {
			return apperr.Domain("check company version", err)
		}
		now := s.clock.Now().UTC()
		if err := current.Block(actorID, reason, now); err != nil {
			return apperr.Domain("BlockCompany", err)
		}
		if err := s.companies.Update(tx, current, expectedCompany); err != nil {
			return apperr.Persistence("save company lifecycle", err)
		}
		if err := s.audit.Create(tx, s.ids.New(), companyID, actorID, companyID, "BlockCompany", reason, now); err != nil {
			return apperr.Persistence("save BlockCompany audit", err)
		}
		{
			payload, err := s.encoder.Encode(event.CompanyBlocked{SchemaVersion: 1, CompanyID: companyID})
			if err != nil {
				return apperr.New(
					apperr.Internal,
					"company_event_encoding_failed",
					"could not encode company event",
					fmt.Errorf("encode BlockCompany: %w", err),
				)
			}
			if err := s.outbox.Create(
				tx,
				s.ids.New(),
				s.ids.New(),
				companyID,
				"Company",
				"CompanyBlocked",
				current.Version,
				payload,
				now,
			); err != nil {
				return apperr.Persistence("save BlockCompany event", err)
			}
		}
		result, err = s.view.GetByID(tx, companyID)
		return apperr.Persistence("read company lifecycle", err)
	})
	if err != nil {
		return readmodel.Company{}, apperr.Persistence("BlockCompany transaction", err)
	}

	return result, nil
}
