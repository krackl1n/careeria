package membership

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/event"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) AcceptInvitation(
	ctx context.Context,
	actorID, companyID, invitationID uuid.UUID,
	expectedCompany, expectedInvitation int64,
) (*invitation.Invitation, *member.Member, int64, error) {
	if actorID == uuid.Nil {
		return nil, nil, 0, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	var result *invitation.Invitation
	var resultMember *member.Member
	var version int64
	err := s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.companies.Lock(tx, companyID)
		if err != nil {
			return apperr.Persistence("lock company", err)
		}
		existing, err := s.members.GetByIdentity(tx, companyID, actorID)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return apperr.Persistence("read recipient membership", err)
		}
		if existing != nil {
			existing, err = s.members.Lock(tx, companyID, existing.ID)
			if err != nil {
				return apperr.Persistence("lock recipient membership", err)
			}
		}
		entity, err := s.invitations.Lock(tx, companyID, invitationID)
		if err != nil {
			return apperr.Persistence("lock invitation", err)
		}
		now := s.clock.Now().UTC()
		if entity.Status == invitation.Accepted {
			if err := entity.Accept(actorID, current, now); err != nil {
				return apperr.Domain("check accepted invitation recipient", err)
			}
			if existing == nil {
				return apperr.New(
					apperr.Internal,
					"company_accepted_membership_missing",
					"accepted invitation has no membership",
					nil,
				)
			}
			result = entity
			resultMember = existing
			version = current.Version
			return nil
		}
		if err := current.ExpectVersion(expectedCompany); err != nil {
			return apperr.Domain("check company version", err)
		}
		if err := entity.ExpectVersion(expectedInvitation); err != nil {
			return apperr.Domain("check invitation version", err)
		}
		if err := entity.Accept(actorID, current, now); err != nil {
			return apperr.Domain("accept invitation", err)
		}
		version, err = s.companies.AdvanceVersion(tx, companyID, expectedCompany, now)
		if err != nil {
			return apperr.Persistence("advance company guard", err)
		}

		if existing == nil {
			existing, err = member.New(s.ids.New(), companyID, actorID, entity.ProposedRole, now)
			if err != nil {
				return apperr.Domain("create accepted membership", err)
			}
			if err := s.members.Create(tx, existing); err != nil {
				return apperr.Persistence("save accepted membership", err)
			}
		} else {
			before := existing.Version
			if err := existing.Rejoin(entity.ProposedRole, now); err != nil {
				return apperr.Domain("rejoin through invitation", err)
			}
			if err := s.members.Update(tx, existing, before); err != nil {
				return apperr.Persistence("save rejoined membership", err)
			}
		}
		if err := s.invitations.Update(tx, entity, expectedInvitation); err != nil {
			return apperr.Persistence("save accepted invitation", err)
		}
		if err := s.audit.Create(tx, s.ids.New(), companyID, actorID, entity.ID, "InvitationAccepted", "", now); err != nil {
			return apperr.Persistence("save InvitationAccepted audit", err)
		}
		{
			payload, err := s.encoder.Encode(event.InvitationClosed{SchemaVersion: 1, CompanyID: companyID, InvitationID: entity.ID, Status: entity.Status})
			if err != nil {
				return apperr.New(
					apperr.Internal,
					"company_event_encoding_failed",
					"could not encode company event",
					fmt.Errorf("encode InvitationClosed: %w", err),
				)
			}
			if err := s.outbox.Create(
				tx,
				s.ids.New(),
				s.ids.New(),
				entity.ID,
				"Invitation",
				"InvitationClosed",
				entity.Version,
				payload,
				now,
			); err != nil {
				return apperr.Persistence("save InvitationClosed event", err)
			}
		}
		if err := s.audit.Create(tx, s.ids.New(), companyID, actorID, existing.ID, "MemberActivated", "", now); err != nil {
			return apperr.Persistence("save activated membership audit", err)
		}
		{
			payload, err := s.encoder.Encode(event.MemberActivated{
				SchemaVersion: 1,
				CompanyID:     companyID,
				MemberID:      existing.ID,
				IdentityID:    existing.IdentityID,
				Role:          existing.Role,
				Status:        existing.Status,
			})
			if err != nil {
				return apperr.New(
					apperr.Internal,
					"company_event_encoding_failed",
					"could not encode company event",
					fmt.Errorf("encode MemberActivated: %w", err),
				)
			}
			if err := s.outbox.Create(
				tx,
				s.ids.New(),
				s.ids.New(),
				existing.ID,
				"Member",
				"MemberActivated",
				existing.Version,
				payload,
				now,
			); err != nil {
				return apperr.Persistence("save MemberActivated event", err)
			}
		}
		result = entity
		resultMember = existing
		return nil
	})
	if err != nil {
		return nil, nil, 0, apperr.Persistence("accept invitation transaction", err)
	}

	return result, resultMember, version, nil
}
