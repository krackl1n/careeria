package assessmenttemplate

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) PublishRevision(
	ctx context.Context,
	actorID, templateID, revisionID uuid.UUID,
	expected int64,
) (*revision.Revision, error) {
	if actorID == uuid.Nil {
		return nil, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	parent, err := s.templates.GetByID(ctx, templateID)
	if err != nil {
		return nil, apperr.Dependency("load template", err)
	}

	scope := access.Scope{CompanyID: parent.CompanyID, TemplateID: parent.ID}
	if err := s.authorizer.Authorize(ctx, actorID, scope, access.ManageTemplate); err != nil {
		return nil, apperr.Access("authorize template", err)
	}

	preview, err := s.revisions.GetByID(ctx, revisionID)
	if err != nil {
		return nil, apperr.Dependency("read publication revision", err)
	}

	if err := preview.RequireTemplate(templateID); err != nil {
		return nil, apperr.Domain("publication scope", err)
	}

	if err := preview.ExpectVersion(expected); err != nil {
		return nil, apperr.Domain("publication version", err)
	}

	languages, err := s.languages.Supported(ctx)
	if err != nil {
		return nil, apperr.Dependency("read runner languages", err)
	}

	if err := preview.RequirePublishable(s.policies, languages, s.clock.Now().UTC()); err != nil {
		return nil, apperr.Domain("validate publication", err)
	}

	files := make([]uuid.UUID, 0, len(preview.Tasks))
	seen := make(map[uuid.UUID]bool)
	for _, item := range preview.Tasks {
		id := item.TestSuiteFileID()
		if id != uuid.Nil && !seen[id] {
			files = append(files, id)
			seen[id] = true
		}
	}

	if len(files) > 0 {
		if err := s.files.RequireRetained(ctx, parent.CompanyID, revisionID, files); err != nil {
			return nil, apperr.Dependency("verify retained test suites", err)
		}
	}

	var result *revision.Revision
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		entity, err := s.revisions.Lock(tx, templateID, revisionID)
		if err != nil {
			return apperr.Dependency("lock publication revision", err)
		}

		if err := entity.ExpectVersion(expected); err != nil {
			return apperr.Domain("publication version", err)
		}

		now := s.clock.Now().UTC()
		if err := entity.Publish(s.policies, languages, now); err != nil {
			return apperr.Domain("publish revision", err)
		}

		if err := s.revisions.Update(tx, entity, expected); err != nil {
			return apperr.Dependency("save publication", err)
		}

		payload, err := s.encoder.Encode(event.TemplateRevisionPublished{
			RevisionID:       entity.ID,
			TemplateID:       templateID,
			AlgorithmVersion: entity.Configuration.ScoringPolicy.AlgorithmVersion(),
			Version:          entity.Version,
			PublishedAt:      entity.PublishedAt,
		})
		if err != nil {
			return apperr.New(apperr.Internal, "assessment_event_encoding_failed", "could not encode TemplateRevisionPublished", err)
		}

		if err := s.outbox.Create(
			tx, s.ids.New(), s.ids.New(), entity.ID,
			"TemplateRevision", "TemplateRevisionPublished",
			entity.Version, payload, now,
		); err != nil {
			return apperr.Dependency("save TemplateRevisionPublished event", err)
		}

		result = entity
		return nil
	})
	if err != nil {
		return nil, apperr.Dependency("publish revision transaction", err)
	}

	return result, nil
}
