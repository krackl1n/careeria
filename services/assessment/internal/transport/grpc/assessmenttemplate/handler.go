package assessmenttemplate

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/template"
)

type Service interface {
	CreateTemplate(
		ctx context.Context,
		actorID, companyID, requestID uuid.UUID,
		title string,
		configuration revision.Configuration,
	) (*template.Template, *revision.Revision, error)
	UpdateTemplate(
		ctx context.Context,
		actorID, templateID uuid.UUID,
		expected int64,
		title string,
	) (*template.Template, error)
	GetTemplate(
		ctx context.Context,
		actorID, templateID uuid.UUID,
	) (*template.Template, error)
	ListCompanyTemplates(
		ctx context.Context,
		actorID, companyID uuid.UUID,
		limit int,
		cursor *readmodel.TimeCursor,
	) (readmodel.TemplatePage, error)
	CreateRevision(
		ctx context.Context,
		actorID, templateID, requestID uuid.UUID,
		expectedTemplate int64,
		configuration revision.Configuration,
	) (*revision.Revision, int64, error)
	UpdateRevision(
		ctx context.Context,
		actorID, templateID, revisionID uuid.UUID,
		expected int64,
		configuration revision.Configuration,
		tasks []task.Task,
	) (*revision.Revision, error)
	GetRevision(
		ctx context.Context,
		actorID, templateID, revisionID uuid.UUID,
	) (*revision.Revision, error)
	ListRevisions(
		ctx context.Context,
		actorID, templateID uuid.UUID,
		limit int,
		beforeOrdinal uint32,
	) (readmodel.RevisionPage, error)
	PublishRevision(
		ctx context.Context,
		actorID, templateID, revisionID uuid.UUID,
		expected int64,
	) (*revision.Revision, error)
}

type Handler struct {
	pb.UnimplementedAssessmentTemplateServiceServer
	service         Service
	defaultPageSize int
}

func NewHandler(service Service, defaultPageSize int) (*Handler, error) {
	if service == nil {
		return nil, fmt.Errorf("assessment template service is required")
	}

	if defaultPageSize < 1 || defaultPageSize > 100 {
		return nil, fmt.Errorf("assessment template default page size must be within 1..100")
	}

	return &Handler{service: service, defaultPageSize: defaultPageSize}, nil
}
