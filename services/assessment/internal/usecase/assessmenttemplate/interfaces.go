package assessmenttemplate

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/template"
)

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type Authorizer interface {
	Authorize(context.Context, uuid.UUID, access.Scope, access.Action) error
}

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	New() uuid.UUID
}

type EventEncoder interface {
	Encode(any) ([]byte, error)
}

type RequestHasher interface {
	HashTemplate(uuid.UUID, uuid.UUID, string, revision.Configuration) (string, error)
	HashRevision(uuid.UUID, uuid.UUID, revision.Configuration) (string, error)
}

type CreationRetry interface {
	Do(context.Context, func(context.Context) error) error
}

type OutboxRepository interface {
	Create(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, string, string, int64, []byte, time.Time) error
}

type TemplateRepository interface {
	Create(context.Context, *template.Template, uuid.UUID, string) error
	GetByID(context.Context, uuid.UUID) (*template.Template, error)
	Lock(context.Context, uuid.UUID) (*template.Template, error)
	Update(context.Context, *template.Template, int64) error
	List(context.Context, uuid.UUID, int, *readmodel.TimeCursor) (readmodel.TemplatePage, error)
}

type RevisionRepository interface {
	Create(context.Context, *revision.Revision, uuid.UUID, string) error
	GetByID(context.Context, uuid.UUID) (*revision.Revision, error)
	GetByOrdinal(context.Context, uuid.UUID, uint32) (*revision.Revision, error)
	Lock(context.Context, uuid.UUID, uuid.UUID) (*revision.Revision, error)
	Update(context.Context, *revision.Revision, int64) error
	List(context.Context, uuid.UUID, int, uint32) (readmodel.RevisionPage, error)
}

type CreationRequests interface {
	GetTemplate(context.Context, uuid.UUID) (uuid.UUID, string, error)
	GetRevision(context.Context, uuid.UUID) (uuid.UUID, string, error)
}

type TestSuites interface {
	RequireRetained(context.Context, uuid.UUID, uuid.UUID, []uuid.UUID) error
}

type Languages interface {
	Supported(context.Context) ([]string, error)
}

type ScoringPolicies interface {
	ValidatePolicy(assessmenttype.Type, grading.Policy) error
}
