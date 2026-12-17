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
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) CreateCompany(ctx context.Context, actorID, requestID uuid.UUID, profile company.Profile) (readmodel.Company, *member.Member, error) {
	if actorID == uuid.Nil {
		return readmodel.Company{}, nil, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	if requestID == uuid.Nil {
		return readmodel.Company{}, nil, apperr.Domain("create company request ID", domain.ErrInvalid)
	}

	grant, err := s.authorizer.Authorize(ctx, actorID, uuid.Nil, access.CreateCompany)
	if err != nil {
		return readmodel.Company{}, nil, apperr.Authorization("authorize company creation", err)
	}

	if err := grant.RequirePlatform(); err != nil {
		return readmodel.Company{}, nil, apperr.Domain("check creation permission", err)
	}

	requestHash, err := s.hasher.Hash(actorID, profile)
	if err != nil {
		return readmodel.Company{}, nil, apperr.New(apperr.Internal, "company_request_hash_failed", "could not hash creation attributes", err)
	}

	var result readmodel.Company
	var resultOwner *member.Member
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		id, storedHash, receiptErr := s.receipts.GetCompany(tx, requestID)
		if receiptErr == nil {
			if storedHash != requestHash {
				return apperr.New(
					apperr.AlreadyExists,
					"company_request_reused",
					"creation key was used with different attributes",
					nil,
				)
			}
			if _, err := s.companies.Lock(tx, id); err != nil {
				return apperr.Persistence("lock created company", err)
			}
			existing, err := s.view.GetByID(tx, id)
			if err != nil {
				return apperr.Persistence("read created company", err)
			}
			owner, err := s.members.GetByIdentity(tx, id, actorID)
			if errors.Is(err, domain.ErrNotFound) {
				return apperr.Domain("read creation actor", domain.ErrForbidden)
			}
			if err != nil {
				return apperr.Persistence("read creation actor", err)
			}
			if err := owner.RequireActiveRole(owner.Role); err != nil {
				return apperr.Domain("check creation replay access", err)
			}
			result = existing
			resultOwner = owner
			return nil
		}
		if !errors.Is(receiptErr, domain.ErrNotFound) {
			return apperr.Persistence("find company creation receipt", receiptErr)
		}
		now := s.clock.Now().UTC()
		entity, err := company.New(s.ids.New(), profile, now)
		if err != nil {
			return apperr.Domain("create company", err)
		}
		owner, err := member.New(s.ids.New(), entity.ID, actorID, role.Owner, now)
		if err != nil {
			return apperr.Domain("create first company owner", err)
		}
		if err := s.companies.Create(tx, entity, requestID, requestHash); err != nil {
			return apperr.Persistence("save company", err)
		}
		if err := s.members.Create(tx, owner); err != nil {
			return apperr.Persistence("save first owner", err)
		}
		companyID := entity.ID
		if err := s.audit.Create(tx, s.ids.New(), companyID, actorID, entity.ID, "CompanyCreated", "", now); err != nil {
			return apperr.Persistence("save CompanyCreated audit", err)
		}
		{
			payload, err := s.encoder.Encode(event.CompanyCreated{SchemaVersion: 1, CompanyID: entity.ID, OwnerMemberID: owner.ID, OwnerIdentityID: actorID})
			if err != nil {
				return apperr.New(
					apperr.Internal,
					"company_event_encoding_failed",
					"could not encode company event",
					fmt.Errorf("encode CompanyCreated: %w", err),
				)
			}
			if err := s.outbox.Create(tx, s.ids.New(), s.ids.New(), entity.ID, "Company", "CompanyCreated", entity.Version, payload, now); err != nil {
				return apperr.Persistence("save CompanyCreated event", err)
			}
		}
		if err := s.audit.Create(tx, s.ids.New(), companyID, actorID, owner.ID, "MemberActivated", "", now); err != nil {
			return apperr.Persistence("save first owner audit", err)
		}
		{
			payload, err := s.encoder.Encode(event.MemberActivated{
				SchemaVersion: 1,
				CompanyID:     entity.ID,
				MemberID:      owner.ID,
				IdentityID:    owner.IdentityID,
				Role:          owner.Role,
				Status:        owner.Status,
			})
			if err != nil {
				return apperr.New(
					apperr.Internal,
					"company_event_encoding_failed",
					"could not encode company event",
					fmt.Errorf("encode MemberActivated: %w", err),
				)
			}
			if err := s.outbox.Create(tx, s.ids.New(), s.ids.New(), owner.ID, "Member", "MemberActivated", owner.Version, payload, now); err != nil {
				return apperr.Persistence("save MemberActivated event", err)
			}
		}
		result = readmodel.Company{Company: entity, VerificationState: verification.Unverified}
		resultOwner = owner
		return nil
	})
	if errors.Is(err, domain.ErrAlreadyExists) {
		original := err
		err = s.transactions.Do(ctx, func(tx context.Context) error {
			id, storedHash, receiptErr := s.receipts.GetCompany(tx, requestID)
			if receiptErr == nil {
				if storedHash != requestHash {
					return apperr.New(
						apperr.AlreadyExists,
						"company_request_reused",
						"creation key was used with different attributes",
						nil,
					)
				}
				if _, err := s.companies.Lock(tx, id); err != nil {
					return apperr.Persistence("lock created company", err)
				}
				existing, err := s.view.GetByID(tx, id)
				if err != nil {
					return apperr.Persistence("read created company", err)
				}
				owner, err := s.members.GetByIdentity(tx, id, actorID)
				if errors.Is(err, domain.ErrNotFound) {
					return apperr.Domain("read creation actor", domain.ErrForbidden)
				}
				if err != nil {
					return apperr.Persistence("read creation actor", err)
				}
				if err := owner.RequireActiveRole(owner.Role); err != nil {
					return apperr.Domain("check creation replay access", err)
				}
				result = existing
				resultOwner = owner
				return nil
			}
			if !errors.Is(receiptErr, domain.ErrNotFound) {
				return apperr.Persistence("find company creation receipt", receiptErr)
			}
			return original
		})
	}

	if err != nil {
		return readmodel.Company{}, nil, apperr.Persistence("create company transaction", err)
	}

	return result, resultOwner, nil
}
