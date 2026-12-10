package membership

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/event"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) ChangeRole(
	ctx context.Context,
	actorID, companyID, memberID uuid.UUID,
	expectedCompany, expectedMember int64,
	nextRole role.Role,
) (*member.Member, int64, error) {
	if actorID == uuid.Nil {
		return nil, 0, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	grant, err := s.authorizer.Authorize(ctx, actorID, companyID, access.ChangeRole)
	if err != nil {
		return nil, 0, apperr.Authorization("authorize ChangeRole", err)
	}

	var result *member.Member
	var version int64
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
		entity, err := s.members.Lock(tx, companyID, memberID)
		if err != nil {
			return apperr.Persistence("lock target member", err)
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
		if err := entity.ChangeRole(nextRole, count, now); err != nil {
			return apperr.Domain("ChangeRole", err)
		}
		if err := s.members.Update(tx, entity, expectedMember); err != nil {
			return apperr.Persistence("save member", err)
		}
		if err := s.audit.Create(tx, s.ids.New(), companyID, actorID, entity.ID, "ChangeRole", "", now); err != nil {
			return apperr.Persistence("save ChangeRole audit", err)
		}
		{
			payload, err := s.encoder.Encode(event.MemberRoleChanged{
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
					fmt.Errorf("encode MemberRoleChanged: %w", err),
				)
			}
			if err := s.outbox.Create(
				tx,
				s.ids.New(),
				s.ids.New(),
				entity.ID,
				"Member",
				"MemberRoleChanged",
				entity.Version,
				payload,
				now,
			); err != nil {
				return apperr.Persistence("save MemberRoleChanged event", err)
			}
		}
		result = entity
		return nil
	})
	if err != nil {
		return nil, 0, apperr.Persistence("ChangeRole transaction", err)
	}

	return result, version, nil
}
