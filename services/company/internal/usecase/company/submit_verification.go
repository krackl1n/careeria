package company

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/event"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) SubmitVerification(ctx context.Context, actorID, companyID, requestID uuid.UUID, expectedCompany int64) (*verification.Request, int64, error) {
	if actorID == uuid.Nil {
		return nil, 0, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	grant, err := s.authorizer.Authorize(ctx, actorID, companyID, access.SubmitVerification)
	if err != nil {
		return nil, 0, apperr.Authorization("authorize SubmitVerification", err)
	}

	if requestID == uuid.Nil {
		return nil, 0, apperr.Domain("verification creation request ID", domain.ErrInvalid)
	}

	requestHash, err := s.hasher.Hash(actorID, companyID, expectedCompany)
	if err != nil {
		return nil, 0, apperr.New(apperr.Internal, "company_request_hash_failed", "could not hash submission attributes", err)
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
		if err := grant.RequireMember(current, actor, actorID); err != nil {
			return apperr.Domain("check current company access", err)
		}
		id, storedHash, receiptErr := s.receipts.GetVerification(tx, requestID)
		if receiptErr == nil {
			if storedHash != requestHash {
				return apperr.New(
					apperr.AlreadyExists,
					"company_request_reused",
					"creation key was used with different attributes",
					nil,
				)
			}
			result, err = s.verifications.GetByID(tx, companyID, id)
			version = current.Version
			return apperr.Persistence("read submitted verification", err)
		}
		if !errors.Is(receiptErr, domain.ErrNotFound) {
			return apperr.Persistence("find verification creation receipt", receiptErr)
		}
		if err := current.ExpectVersion(expectedCompany); err != nil {
			return apperr.Domain("check company version", err)
		}
		latest, err := s.verifications.GetLatest(tx, companyID)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return apperr.Persistence("read latest verification", err)
		}
		ordinal, err := latest.NextOrdinal()
		if err != nil {
			return apperr.Domain("allocate verification ordinal", err)
		}
		now := s.clock.Now().UTC()
		entity, err := verification.New(s.ids.New(), actorID, current, ordinal, now)
		if err != nil {
			return apperr.Domain("submit verification", err)
		}
		version, err = s.companies.AdvanceVersion(tx, companyID, expectedCompany, now)
		if err != nil {
			return apperr.Persistence("advance company guard", err)
		}
		if err := s.verifications.Create(tx, entity, requestID, requestHash); err != nil {
			return apperr.Persistence("save verification", err)
		}
		if err := s.audit.Create(tx, s.ids.New(), companyID, actorID, entity.ID, "CompanyVerificationSubmitted", "", now); err != nil {
			return apperr.Persistence("save CompanyVerificationSubmitted audit", err)
		}
		{
			payload, err := s.encoder.Encode(event.CompanyVerificationSubmitted{SchemaVersion: 1, CompanyID: companyID, RequestID: entity.ID, Ordinal: entity.Ordinal})
			if err != nil {
				return apperr.New(
					apperr.Internal,
					"company_event_encoding_failed",
					"could not encode company event",
					fmt.Errorf("encode CompanyVerificationSubmitted: %w", err),
				)
			}
			if err := s.outbox.Create(
				tx,
				s.ids.New(),
				s.ids.New(),
				entity.ID,
				"VerificationRequest",
				"CompanyVerificationSubmitted",
				entity.Version,
				payload,
				now,
			); err != nil {
				return apperr.Persistence("save CompanyVerificationSubmitted event", err)
			}
		}
		result = entity
		return nil
	})
	if err != nil {
		return nil, 0, apperr.Persistence("submit verification transaction", err)
	}

	return result, version, nil
}
