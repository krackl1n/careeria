package membership

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) ListInvitations(
	ctx context.Context,
	actorID, companyID uuid.UUID,
	statuses []invitation.Status,
	limit int,
	cursor *readmodel.Cursor,
) (readmodel.InvitationPage, int64, error) {
	if actorID == uuid.Nil {
		return readmodel.InvitationPage{}, 0, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	grant, err := s.authorizer.Authorize(ctx, actorID, companyID, access.ReadInvitations)
	if err != nil {
		return readmodel.InvitationPage{}, 0, apperr.Authorization("authorize ReadInvitations", err)
	}

	var result readmodel.InvitationPage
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
		if err := grant.RequireAccess(current, actor, actorID); err != nil {
			return apperr.Domain("check current company access", err)
		}
		result, err = s.invitations.List(tx, companyID, statuses, limit, cursor)
		version = current.Version
		return apperr.Persistence("read invitations", err)
	})
	if err != nil {
		return readmodel.InvitationPage{}, 0, apperr.Persistence("ListInvitations transaction", err)
	}

	return result, version, nil
}
