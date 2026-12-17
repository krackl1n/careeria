package invitationexpiry

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/event"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) ExpireInvitations(ctx context.Context, actorID uuid.UUID, limit int) (int, error) {
	if actorID == uuid.Nil {
		return 0, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted worker identity is required", nil)
	}

	if limit < 1 {
		return 0, apperr.Domain("expiry batch limit", domain.ErrInvalid)
	}

	grant, err := s.authorizer.Authorize(ctx, actorID, uuid.Nil, access.ExpireInvitations)
	if err != nil {
		return 0, apperr.Authorization("authorize invitation expiry", err)
	}

	if err := grant.RequirePlatform(); err != nil {
		return 0, apperr.Domain("check expiry worker permission", err)
	}

	count := 0
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		now := s.clock.Now().UTC()
		companies, err := s.companies.LockWithExpiredInvitations(tx, now, limit)
		if err != nil {
			return apperr.Persistence("lock expiry companies", err)
		}
		if len(companies) == 0 {
			return nil
		}
		companyIDs := make([]uuid.UUID, len(companies))
		for i, c := range companies {
			companyIDs[i] = c.ID
		}
		entities, err := s.invitations.LockExpired(tx, companyIDs, now, limit)
		if err != nil {
			return apperr.Persistence("lock expired invitations", err)
		}
		if len(entities) == 0 {
			return nil
		}
		touched := make(map[uuid.UUID]bool)
		auditIDs := make([]uuid.UUID, len(entities))
		auditCompanies := make([]uuid.UUID, len(entities))
		subjectIDs := make([]uuid.UUID, len(entities))
		outboxIDs := make([]uuid.UUID, len(entities))
		eventIDs := make([]uuid.UUID, len(entities))
		versions := make([]int64, len(entities))
		payloads := make([][]byte, len(entities))
		for i, entity := range entities {
			if err := entity.Expire(now); err != nil {
				return apperr.Domain("expire invitation", err)
			}
			payload, err := s.encoder.Encode(event.InvitationClosed{SchemaVersion: 1, CompanyID: entity.CompanyID, InvitationID: entity.ID, Status: entity.Status})
			if err != nil {
				return apperr.New(apperr.Internal, "company_event_encoding_failed", "could not encode invitation expiry", err)
			}
			touched[entity.CompanyID] = true
			auditIDs[i] = s.ids.New()
			auditCompanies[i] = entity.CompanyID
			subjectIDs[i] = entity.ID
			outboxIDs[i] = s.ids.New()
			eventIDs[i] = s.ids.New()
			versions[i] = entity.Version
			payloads[i] = payload
		}
		changedCompanies := make([]*company.Company, 0, len(touched))
		for _, c := range companies {
			if touched[c.ID] {
				changedCompanies = append(changedCompanies, c)
			}
		}
		if err := s.companies.AdvanceVersions(tx, changedCompanies, now); err != nil {
			return apperr.Persistence("advance expiry company guards", err)
		}
		if err := s.invitations.UpdateMany(tx, entities); err != nil {
			return apperr.Persistence("save expired invitations", err)
		}
		if err := s.audit.CreateMany(tx, auditIDs, auditCompanies, subjectIDs, actorID, "InvitationExpired", now); err != nil {
			return apperr.Persistence("save expiry audit", err)
		}
		if err := s.outbox.CreateMany(tx, outboxIDs, eventIDs, subjectIDs, "Invitation", "InvitationClosed", versions, payloads, now); err != nil {
			return apperr.Persistence("save expiry events", err)
		}
		count = len(entities)
		return nil
	})
	if err != nil {
		return 0, apperr.Persistence("expire invitations transaction", err)
	}

	return count, nil
}
