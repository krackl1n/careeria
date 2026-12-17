package assessmenttemplate

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) ListCompanyTemplates(
	ctx context.Context,
	actorID, companyID uuid.UUID,
	limit int,
	cursor *readmodel.TimeCursor,
) (readmodel.TemplatePage, error) {
	if actorID == uuid.Nil {
		return readmodel.TemplatePage{}, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	if err := s.authorizer.Authorize(ctx, actorID, access.Scope{CompanyID: companyID}, access.ViewTemplate); err != nil {
		return readmodel.TemplatePage{}, apperr.Access("authorize template listing", err)
	}

	result, err := s.templates.List(ctx, companyID, limit, cursor)
	return result, apperr.Dependency("list company templates", err)
}
