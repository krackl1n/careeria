package company

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/event"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) DecideVerification(
	ctx context.Context,
	actorID, companyID, requestID uuid.UUID,
	expectedCompany, expectedRequest int64,
	decision verification.Decision,
	reason string,
) (*verification.Request, int64, error) {
	if actorID == uuid.Nil {
		return nil, 0, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	grant, err := s.authorizer.Authorize(ctx, actorID, companyID, access.DecideVerification)
	if err != nil {
		return nil, 0, apperr.Authorization("authorize DecideVerification", err)
	}

	if err := grant.RequirePlatform(); err != nil {
		return nil, 0, apperr.Domain("check reviewer permission", err)
	}

	var result *verification.Request
	var version int64
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.companies.Lock(tx, companyID)
		if err != nil {
			return apperr.Persistence("lock company", err)
		}
		if err := current.ExpectVersion(expectedCompany); err != nil {
			return apperr.Domain("check company version", err)
		}
		entity, err := s.verifications.Lock(tx, companyID, requestID)
		if err != nil {
			return apperr.Persistence("lock verification", err)
		}
		if err := entity.ExpectVersion(expectedRequest); err != nil {
			return apperr.Domain("check verification version", err)
		}
		latest, err := s.verifications.GetLatest(tx, companyID)
		if err != nil {
			return apperr.Persistence("read latest verification", err)
		}
		now := s.clock.Now().UTC()
		if err := decision.Apply(entity, actorID, reason, current, latest.Ordinal, now); err != nil {
			return apperr.Domain("decide verification", err)
		}
		version, err = s.companies.AdvanceVersion(tx, companyID, expectedCompany, now)
		if err != nil {
			return apperr.Persistence("advance company guard", err)
		}
		if err := s.verifications.Update(tx, entity, expectedRequest); err != nil {
			return apperr.Persistence("save verification decision", err)
		}
		if err := s.audit.Create(tx, s.ids.New(), companyID, actorID, entity.ID, "CompanyVerificationDecided", reason, now); err != nil {
			return apperr.Persistence("save CompanyVerificationDecided audit", err)
		}
		{
			payload, err := s.encoder.Encode(event.CompanyVerificationDecided{SchemaVersion: 1, CompanyID: companyID, RequestID: entity.ID, Status: entity.Status})
			if err != nil {
				return apperr.New(
					apperr.Internal,
					"company_event_encoding_failed",
					"could not encode company event",
					fmt.Errorf("encode CompanyVerificationDecided: %w", err),
				)
			}
			if err := s.outbox.Create(
				tx,
				s.ids.New(),
				s.ids.New(),
				entity.ID,
				"VerificationRequest",
				"CompanyVerificationDecided",
				entity.Version,
				payload,
				now,
			); err != nil {
				return apperr.Persistence("save CompanyVerificationDecided event", err)
			}
		}
		result = entity
		return nil
	})
	if err != nil {
		return nil, 0, apperr.Persistence("decide verification transaction", err)
	}

	return result, version, nil
}
