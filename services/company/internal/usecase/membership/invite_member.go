package membership

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/event"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) InviteMember(
	ctx context.Context,
	actorID, companyID, requestID, inviteeID uuid.UUID,
	expectedCompany int64,
	proposedRole role.Role,
	expiresAt time.Time,
) (*invitation.Invitation, int64, error) {
	if actorID == uuid.Nil {
		return nil, 0, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	grant, err := s.authorizer.Authorize(ctx, actorID, companyID, access.InviteMember)
	if err != nil {
		return nil, 0, apperr.Authorization("authorize InviteMember", err)
	}

	if requestID == uuid.Nil {
		return nil, 0, apperr.Domain("invitation creation request ID", domain.ErrInvalid)
	}

	requestHash, err := s.hasher.Hash(actorID, companyID, expectedCompany, inviteeID, proposedRole, expiresAt.UTC())
	if err != nil {
		return nil, 0, apperr.New(apperr.Internal, "company_request_hash_failed", "could not hash invitation attributes", err)
	}
	_, _, receiptErr := s.receipts.GetInvitation(ctx, requestID)
	if errors.Is(receiptErr, domain.ErrNotFound) {
		if err := s.identities.RequireIdentity(ctx, inviteeID); err != nil {
			return nil, 0, apperr.IdentityDirectory("verify invitation recipient identity", err)
		}
	} else if receiptErr != nil {
		return nil, 0, apperr.Persistence("find invitation creation receipt", receiptErr)
	}

	var result *invitation.Invitation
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
		id, storedHash, receiptErr := s.receipts.GetInvitation(tx, requestID)
		if receiptErr == nil {
			if storedHash != requestHash {
				return apperr.New(
					apperr.AlreadyExists,
					"company_request_reused",
					"creation key was used with different attributes",
					nil,
				)
			}
			result, err = s.invitations.GetByID(tx, companyID, id)
			version = current.Version
			return apperr.Persistence("read created invitation", err)
		}
		if !errors.Is(receiptErr, domain.ErrNotFound) {
			return apperr.Persistence("find invitation creation receipt", receiptErr)
		}
		if err := current.ExpectVersion(expectedCompany); err != nil {
			return apperr.Domain("check company version", err)
		}
		existingMember, err := s.members.GetByIdentity(tx, companyID, inviteeID)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return apperr.Persistence("read invitee membership", err)
		}
		if existingMember != nil {
			if err := existingMember.RequireInvitation(); err != nil {
				return apperr.Domain("check invitee membership", err)
			}
		}
		now := s.clock.Now().UTC()
		entity, err := invitation.New(s.ids.New(), current, inviteeID, actorID, proposedRole, expiresAt, now)
		if err != nil {
			return apperr.Domain("create invitation", err)
		}
		version, err = s.companies.AdvanceVersion(tx, companyID, expectedCompany, now)
		if err != nil {
			return apperr.Persistence("advance company guard", err)
		}

		pending, err := s.invitations.GetPendingByIdentity(tx, companyID, inviteeID)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return apperr.Persistence("read pending invitation", err)
		}
		if pending != nil {
			pending, err = s.invitations.Lock(tx, companyID, pending.ID)
			if err != nil {
				return apperr.Persistence("lock prior invitation", err)
			}
			before := pending.Version
			if err := pending.Expire(now); err != nil {
				return apperr.Domain("close prior pending invitation", err)
			}
			if err := s.invitations.Update(tx, pending, before); err != nil {
				return apperr.Persistence("save expired invitation", err)
			}
			if err := s.audit.Create(tx, s.ids.New(), companyID, actorID, pending.ID, "InvitationExpired", "", now); err != nil {
				return apperr.Persistence("save InvitationExpired audit", err)
			}
			{
				payload, err := s.encoder.Encode(event.InvitationClosed{SchemaVersion: 1, CompanyID: companyID, InvitationID: pending.ID, Status: pending.Status})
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
					pending.ID,
					"Invitation",
					"InvitationClosed",
					pending.Version,
					payload,
					now,
				); err != nil {
					return apperr.Persistence("save InvitationClosed event", err)
				}
			}
		}
		if err := s.invitations.Create(tx, entity, requestID, requestHash); err != nil {
			return apperr.Persistence("save invitation", err)
		}
		if err := s.audit.Create(tx, s.ids.New(), companyID, actorID, entity.ID, "InvitationCreated", "", now); err != nil {
			return apperr.Persistence("save InvitationCreated audit", err)
		}
		{
			payload, err := s.encoder.Encode(event.InvitationCreated{
				SchemaVersion:     1,
				CompanyID:         companyID,
				InvitationID:      entity.ID,
				InviteeIdentityID: entity.InviteeIdentityID,
				ProposedRole:      entity.ProposedRole,
				ExpiresAt:         entity.ExpiresAt,
			})
			if err != nil {
				return apperr.New(
					apperr.Internal,
					"company_event_encoding_failed",
					"could not encode company event",
					fmt.Errorf("encode InvitationCreated: %w", err),
				)
			}
			if err := s.outbox.Create(
				tx,
				s.ids.New(),
				s.ids.New(),
				entity.ID,
				"Invitation",
				"InvitationCreated",
				entity.Version,
				payload,
				now,
			); err != nil {
				return apperr.Persistence("save InvitationCreated event", err)
			}
		}
		result = entity
		return nil
	})
	if err != nil {
		return nil, 0, apperr.Persistence("invite member transaction", err)
	}

	return result, version, nil
}
