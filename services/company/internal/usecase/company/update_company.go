package company

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/event"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) UpdateCompany(ctx context.Context, actorID, companyID uuid.UUID, expectedCompany int64, profile company.Profile) (readmodel.Company, error) {
	if actorID == uuid.Nil {
		return readmodel.Company{}, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	grant, err := s.authorizer.Authorize(ctx, actorID, companyID, access.UpdateCompany)
	if err != nil {
		return readmodel.Company{}, apperr.Authorization("authorize UpdateCompany", err)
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
		actor, err := s.members.GetByIdentity(tx, companyID, actorID)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return apperr.Persistence("read local actor membership", err)
		}
		if err := grant.RequireMember(current, actor, actorID); err != nil {
			return apperr.Domain("check current company access", err)
		}
		now := s.clock.Now().UTC()
		changed, err := current.ReviseProfile(profile, now)
		if err != nil {
			return apperr.Domain("revise company profile", err)
		}
		if err := s.companies.Update(tx, current, expectedCompany); err != nil {
			return apperr.Persistence("save company profile", err)
		}
		if changed {
			latest, err := s.verifications.GetLatest(tx, companyID)
			if err != nil && !errors.Is(err, domain.ErrNotFound) {
				return apperr.Persistence("read latest verification", err)
			}
			if err == nil {
				latest, err = s.verifications.Lock(tx, companyID, latest.ID)
				if err != nil {
					return apperr.Persistence("lock latest verification", err)
				}
				before := latest.Version
				if err := latest.InvalidateIfRegistrationChanged(current, now); err != nil {
					return apperr.Domain("invalidate changed registration", err)
				}
				if latest.Version != before {
					if err := s.verifications.Update(tx, latest, before); err != nil {
						return apperr.Persistence("save invalidated verification", err)
					}
					{
						payload, err := s.encoder.Encode(event.CompanyVerificationInvalidated{SchemaVersion: 1, CompanyID: companyID, RequestID: latest.ID, Status: latest.Status})
						if err != nil {
							return apperr.New(
								apperr.Internal,
								"company_event_encoding_failed",
								"could not encode company event",
								fmt.Errorf("encode CompanyVerificationInvalidated: %w", err),
							)
						}
						if err := s.outbox.Create(
							tx,
							s.ids.New(),
							s.ids.New(),
							latest.ID,
							"VerificationRequest",
							"CompanyVerificationInvalidated",
							latest.Version,
							payload,
							now,
						); err != nil {
							return apperr.Persistence("save CompanyVerificationInvalidated event", err)
						}
					}
				}
			}
		}
		if err := s.audit.Create(tx, s.ids.New(), companyID, actorID, companyID, "CompanyUpdated", "", now); err != nil {
			return apperr.Persistence("save CompanyUpdated audit", err)
		}
		{
			payload, err := s.encoder.Encode(event.CompanyUpdated{SchemaVersion: 1, CompanyID: companyID})
			if err != nil {
				return apperr.New(
					apperr.Internal,
					"company_event_encoding_failed",
					"could not encode company event",
					fmt.Errorf("encode CompanyUpdated: %w", err),
				)
			}
			if err := s.outbox.Create(
				tx,
				s.ids.New(),
				s.ids.New(),
				companyID,
				"Company",
				"CompanyUpdated",
				current.Version,
				payload,
				now,
			); err != nil {
				return apperr.Persistence("save CompanyUpdated event", err)
			}
		}
		result, err = s.view.GetByID(tx, companyID)
		return apperr.Persistence("read updated company", err)
	})
	if err != nil {
		return readmodel.Company{}, apperr.Persistence("update company transaction", err)
	}

	return result, nil
}
