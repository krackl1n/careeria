package notification

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/notification/internal/domain/attempt"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/inapp"
	"github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/domain/policy"
	"github.com/krackl1n/careeria/services/notification/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/notification/internal/domain/recipient"
	"github.com/krackl1n/careeria/services/notification/internal/domain/revision"
	"github.com/krackl1n/careeria/services/notification/internal/domain/source"
	"github.com/krackl1n/careeria/services/notification/internal/domain/template"
	"github.com/krackl1n/careeria/services/notification/internal/usecase/apperr"
)

type JobRepository interface {
	Create(context.Context, *job.Job, uuid.UUID, string) error
	CreateMany(context.Context, []*job.Job) error
	GetByID(context.Context, uuid.UUID) (*job.Job, error)
	Lock(context.Context, uuid.UUID) (*job.Job, error)
	CreationReceipt(context.Context, uuid.UUID) (uuid.UUID, string, error)
	Update(context.Context, *job.Job, int64) error
	UpdateMany(context.Context, []*job.Job) error
	LockDue(context.Context, time.Time, int) ([]*job.Job, error)
	LockExpired(context.Context, time.Time, int) ([]*job.Job, error)
}

type TemplateRepository interface {
	GetByID(context.Context, uuid.UUID) (*template.Template, error)
	GetMany(context.Context, []uuid.UUID) ([]*template.Template, error)
}

type RevisionRepository interface {
	GetByID(context.Context, uuid.UUID) (*revision.Revision, error)
	GetMany(context.Context, []uuid.UUID) ([]*revision.Revision, error)
}

type AttemptRepository interface {
	Create(context.Context, *attempt.Attempt) error
	Update(context.Context, *attempt.Attempt) error
	GetByLeases(context.Context, []uuid.UUID, []uuid.UUID) ([]*attempt.Attempt, error)
	UpdateMany(context.Context, []*attempt.Attempt) error
}

type InboxRepository interface {
	Create(context.Context, *inapp.Notification) error
	List(context.Context, uuid.UUID, int, *readmodel.Cursor) (readmodel.InboxPage, error)
}

type EventInbox interface {
	Apply(context.Context, source.Receipt, func(context.Context) error) error
}

type QuarantineRepository interface {
	Create(context.Context, string, string, int32, int64, string, string, time.Time) error
}

type EmailSender interface {
	Send(context.Context, uuid.UUID, recipient.Email, content.Message) (string, error)
}

type RecipientDirectory interface {
	GetEmail(context.Context, uuid.UUID) (recipient.Email, error)
}

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type Authorizer interface {
	Schedule(context.Context, uuid.UUID, uuid.UUID) error
	Cancel(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error
}

type Renderer interface {
	Render(context.Context, *revision.Revision, content.Parameters) (content.Message, error)
}

type Streams interface {
	Subscribe(uuid.UUID) (readmodel.Subscription, error)
}

type Clock interface{ Now() time.Time }
type IDs interface{ New() uuid.UUID }
type Hasher interface{ Hash(...any) (string, error) }
type Backoff interface{ Delay(int) time.Duration }
type Service struct {
	email        EmailSender
	recipients   RecipientDirectory
	jobs         JobRepository
	templates    TemplateRepository
	revisions    RevisionRepository
	attempts     AttemptRepository
	inbox        InboxRepository
	events       EventInbox
	quarantine   QuarantineRepository
	transactions TransactionManager
	authorizer   Authorizer
	renderer     Renderer
	streams      Streams
	clock        Clock
	ids          IDs
	hasher       Hasher
	backoff      Backoff
	limits       policy.Delivery
}

func NewService(
	jobs JobRepository,
	templates TemplateRepository,
	revisions RevisionRepository,
	attempts AttemptRepository,
	inbox InboxRepository,
	events EventInbox,
	quarantine QuarantineRepository,
	transactions TransactionManager,
	authorizer Authorizer,
	renderer Renderer,
	streams Streams,
	clock Clock,
	ids IDs,
	hasher Hasher,
	backoff Backoff,
	recipients RecipientDirectory,
	email EmailSender,
	limits policy.Delivery,
) (*Service, error) {
	for _, dependency := range []struct {
		name  string
		value any
	}{
		{"recipients", recipients},
		{"jobs", jobs},
		{"templates", templates},
		{"revisions", revisions},
		{"attempts", attempts},
		{"inbox", inbox},
		{"events", events},
		{"quarantine", quarantine},
		{"transactions", transactions},
		{"authorizer", authorizer},
		{"renderer", renderer},
		{"streams", streams},
		{"clock", clock},
		{"ids", ids},
		{"hasher", hasher},
		{"backoff", backoff},
	} {
		if dependency.value == nil {
			return nil, apperr.New(apperr.Internal, "notification_dependency_missing", fmt.Sprintf("notification dependency %s is required", dependency.name), nil)
		}
	}
	if err := limits.Validate(); err != nil {
		return nil, apperr.Wrap("notification delivery policy", err)
	}
	return &Service{
		email:        email,
		recipients:   recipients,
		jobs:         jobs,
		templates:    templates,
		revisions:    revisions,
		attempts:     attempts,
		inbox:        inbox,
		events:       events,
		quarantine:   quarantine,
		transactions: transactions,
		authorizer:   authorizer,
		renderer:     renderer,
		streams:      streams,
		clock:        clock,
		ids:          ids,
		hasher:       hasher,
		backoff:      backoff,
		limits:       limits,
	}, nil
}
