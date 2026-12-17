package membership

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) GetInvitation(ctx context.Context, actorID, companyID, invitationID uuid.UUID) (*invitation.Invitation, int64, error) {
	if actorID == uuid.Nil {
		return nil, 0, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}
	preview, err := s.invitations.GetByID(ctx, companyID, invitationID)
	if err != nil {
		return nil, 0, apperr.Persistence("read invitation addressee", err)
	}

	var grant access.Grant
	if preview.InviteeIdentityID != actorID {
		grant, err = s.authorizer.Authorize(ctx, actorID, companyID, access.ReadInvitation)
		if err != nil {
			return nil, 0, apperr.Authorization("authorize invitation read", err)
		}
	}

	var result *invitation.Invitation
	var version int64
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.companies.Lock(tx, companyID)
		if err != nil {
			return apperr.Persistence("lock company", err)
		}
		if preview.InviteeIdentityID != actorID {
			actor, err := s.members.GetByIdentity(tx, companyID, actorID)
			if err != nil && !errors.Is(err, domain.ErrNotFound) {
				return apperr.Persistence("read local actor membership", err)
			}
			if err := grant.RequireAccess(current, actor, actorID); err != nil {
				return apperr.Domain("check current company access", err)
			}
		}
		result, err = s.invitations.GetByID(tx, companyID, invitationID)
		version = current.Version
		return apperr.Persistence("read invitation", err)
	})
	if err != nil {
		return nil, 0, apperr.Persistence("get invitation transaction", err)
	}

	return result, version, nil
}
