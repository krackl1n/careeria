package sessionexecution

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/evaluation"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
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
	HashAssignment(uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, []uuid.UUID, time.Time) (string, error)
	HashSubmission(uuid.UUID, uuid.UUID, uuid.UUID, string, string) (string, error)
	HashReview(uuid.UUID, uuid.UUID, []grading.ReviewScore, string) (string, error)
}

type CreationRetry interface {
	Do(context.Context, func(context.Context) error) error
}

type OutboxRepository interface {
	Create(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, string, string, int64, []byte, time.Time) error
}

type TemplateRepository interface {
	GetByID(context.Context, uuid.UUID) (*template.Template, error)
}

type RevisionRepository interface {
	GetByID(context.Context, uuid.UUID) (*revision.Revision, error)
}

type SessionRepository interface {
	Create(context.Context, *session.Session, uuid.UUID, string) error
	GetByID(context.Context, uuid.UUID) (*session.Session, error)
	Lock(context.Context, uuid.UUID) (*session.Session, error)
	Update(context.Context, *session.Session, int64) error
}

type SubmissionRepository interface {
	Create(context.Context, *submission.Submission, uuid.UUID, string) error
	GetByID(context.Context, uuid.UUID, uuid.UUID) (*submission.Submission, error)
	List(context.Context, uuid.UUID, int, *readmodel.TimeCursor) (readmodel.SubmissionPage, error)
	ListLatest(context.Context, uuid.UUID) ([]*submission.Submission, error)
}

type ReviewRepository interface {
	Create(context.Context, *review.Review, uuid.UUID, string) error
	GetByID(context.Context, uuid.UUID, uuid.UUID) (*review.Review, error)
	List(context.Context, uuid.UUID) ([]*review.Review, error)
}

type RunnerJobs interface {
	Create(context.Context, *runnerjob.Job) error
}

type CreationRequests interface {
	GetSession(context.Context, uuid.UUID) (uuid.UUID, string, error)
	GetSubmission(context.Context, uuid.UUID) (uuid.UUID, string, error)
	GetReview(context.Context, uuid.UUID) (uuid.UUID, string, error)
}

type AssessmentView interface {
	GetScope(context.Context, uuid.UUID) (access.Scope, error)
	GetOverview(context.Context, uuid.UUID) (readmodel.Overview, error)
	ListAssigned(context.Context, uuid.UUID, []session.Status, int, *readmodel.TimeCursor) (readmodel.AssignedPage, error)
}

type CandidateDirectory interface {
	OwnedCandidateID(context.Context, uuid.UUID) (uuid.UUID, error)
}

type Applications interface {
	RequireCandidate(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error
}

type IdentityDirectory interface {
	RequireActive(context.Context, []uuid.UUID) error
}

type LiveCoding interface {
	IssueAccess(context.Context, uuid.UUID, uuid.UUID, time.Time) (readmodel.LiveCodingAccess, error)
}

type Calculator interface {
	Calculate(*session.Session, *revision.Revision, []*submission.Submission, []*review.Review, time.Time) (evaluation.Result, error)
}
