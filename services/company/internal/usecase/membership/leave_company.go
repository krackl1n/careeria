package membership

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/company/internal/domain/event"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) LeaveCompany(
	ctx context.Context,
	actorID, companyID uuid.UUID,
	expectedCompany, expectedMember int64,
	reason string,
) (*member.Member, int64, error) {
	if actorID == uuid.Nil {
		return nil, 0, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	var result *member.Member
	var version int64
	err := s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.companies.Lock(tx, companyID)
		if err != nil {
			return apperr.Persistence("lock company", err)
		}
		if err := current.ExpectVersion(expectedCompany); err != nil {
			return apperr.Domain("check company version", err)
		}
		entity, err := s.members.GetByIdentity(tx, companyID, actorID)
		if err != nil {
			return apperr.Persistence("read own membership", err)
		}
		entity, err = s.members.Lock(tx, companyID, entity.ID)
		if err != nil {
			return apperr.Persistence("lock own membership", err)
		}
		if err := entity.ExpectVersion(expectedMember); err != nil {
			return apperr.Domain("check member version", err)
		}
		now := s.clock.Now().UTC()
		version, err = s.companies.AdvanceVersion(tx, companyID, expectedCompany, now)
		if err != nil {
			return apperr.Persistence("advance company guard", err)
		}
		count, err := s.members.CountActiveOwners(tx, companyID)
		if err != nil {
			return apperr.Persistence("count active owners", err)
		}
		if err := entity.Leave(actorID, count, now); err != nil {
			return apperr.Domain("leave company", err)
		}
		if err := s.members.Update(tx, entity, expectedMember); err != nil {
			return apperr.Persistence("save own membership", err)
		}
		if err := s.audit.Create(tx, s.ids.New(), companyID, actorID, entity.ID, "MemberLeft", reason, now); err != nil {
			return apperr.Persistence("save MemberLeft audit", err)
		}
		{
			payload, err := s.encoder.Encode(event.MemberRemoved{
				SchemaVersion: 1,
				CompanyID:     companyID,
				MemberID:      entity.ID,
				IdentityID:    entity.IdentityID,
				Role:          entity.Role,
				Status:        entity.Status,
			})
			if err != nil {
				return apperr.New(
					apperr.Internal,
					"company_event_encoding_failed",
					"could not encode company event",
					fmt.Errorf("encode MemberRemoved: %w", err),
				)
			}
			if err := s.outbox.Create(tx, s.ids.New(), s.ids.New(), entity.ID, "Member", "MemberRemoved", entity.Version, payload, now); err != nil {
				return apperr.Persistence("save MemberRemoved event", err)
			}
		}
		result = entity
		return nil
	})
	if err != nil {
		return nil, 0, apperr.Persistence("leave company transaction", err)
	}

	return result, version, nil
}
