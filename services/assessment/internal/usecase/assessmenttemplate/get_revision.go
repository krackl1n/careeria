package assessmenttemplate

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) GetRevision(
	ctx context.Context,
	actorID, templateID, revisionID uuid.UUID,
) (*revision.Revision, error) {
	if actorID == uuid.Nil {
		return nil, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	parent, err := s.templates.GetByID(ctx, templateID)
	if err != nil {
		return nil, apperr.Dependency("load template", err)
	}

	scope := access.Scope{CompanyID: parent.CompanyID, TemplateID: parent.ID}
	if err := s.authorizer.Authorize(ctx, actorID, scope, access.ViewRevision); err != nil {
		return nil, apperr.Access("authorize template", err)
	}

	result, err := s.revisions.GetByID(ctx, revisionID)
	if err != nil {
		return nil, apperr.Dependency("read revision", err)
	}

	if err := result.RequireTemplate(templateID); err != nil {
		return nil, apperr.Domain("revision scope", err)
	}

	return result, nil
}
