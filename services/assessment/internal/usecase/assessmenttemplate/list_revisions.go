package assessmenttemplate

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) ListRevisions(
	ctx context.Context,
	actorID, templateID uuid.UUID,
	limit int,
	beforeOrdinal uint32,
) (readmodel.RevisionPage, error) {
	if actorID == uuid.Nil {
		return readmodel.RevisionPage{}, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	parent, err := s.templates.GetByID(ctx, templateID)
	if err != nil {
		return readmodel.RevisionPage{}, apperr.Dependency("load template", err)
	}

	scope := access.Scope{CompanyID: parent.CompanyID, TemplateID: parent.ID}
	if err := s.authorizer.Authorize(ctx, actorID, scope, access.ViewTemplate); err != nil {
		return readmodel.RevisionPage{}, apperr.Access("authorize template", err)
	}

	result, err := s.revisions.List(ctx, templateID, limit, beforeOrdinal)
	return result, apperr.Dependency("list revisions", err)
}
