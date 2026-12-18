package membership

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) ListMembers(
	ctx context.Context,
	actorID, companyID uuid.UUID,
	statuses []member.Status,
	limit int,
	cursor *readmodel.Cursor,
) (readmodel.MemberPage, int64, error) {
	if actorID == uuid.Nil {
		return readmodel.MemberPage{}, 0, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	grant, err := s.authorizer.Authorize(ctx, actorID, companyID, access.ReadMembers)
	if err != nil {
		return readmodel.MemberPage{}, 0, apperr.Authorization("authorize ReadMembers", err)
	}

	var result readmodel.MemberPage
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
		result, err = s.members.List(tx, companyID, statuses, limit, cursor)
		version = current.Version
		return apperr.Persistence("read members", err)
	})
	if err != nil {
		return readmodel.MemberPage{}, 0, apperr.Persistence("ListMembers transaction", err)
	}

	return result, version, nil
}

func (s *Service) ListMyMemberships(ctx context.Context, actor uuid.UUID) ([]*member.Member, error) {
	return s.members.ListActiveByIdentity(ctx, actor)
}
