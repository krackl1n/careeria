package repository_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	conversationdomain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reservation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/cleanupretry"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/creationretry"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/events"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/requesthash"
	cleanupservice "github.com/krackl1n/careeria/services/communication/internal/usecase/attachmentcleanup"
	conversationservice "github.com/krackl1n/careeria/services/communication/internal/usecase/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/messaging"
	"github.com/krackl1n/careeria/txmanager"
)

type manualClock struct {
	mu sync.RWMutex
	at time.Time
}

func (c *manualClock) Now() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.at
}

func (c *manualClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(d)
}

type testIDs struct{}

func (testIDs) New() uuid.UUID {
	return uuid.New()
}

func requireExternalContext(ctx context.Context) error {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); ok && tx != nil {
		return errors.New("external dependency called inside database transaction")
	}
	return ctx.Err()
}

type serviceAuthorizer struct {
	mu     sync.RWMutex
	denied map[access.Action]error
}

func (a *serviceAuthorizer) Authorize(ctx context.Context, actorID uuid.UUID, _ access.Resource, action access.Action) error {
	if err := requireExternalContext(ctx); err != nil {
		return err
	}
	if actorID == uuid.Nil {
		return domain.ErrForbidden
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.denied[action]
}

func (a *serviceAuthorizer) Deny(action access.Action, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.denied[action] = err
}

type identityDirectory struct{ err error }

func (d *identityDirectory) RequireActive(ctx context.Context, ids []uuid.UUID) error {
	if err := requireExternalContext(ctx); err != nil {
		return err
	}
	for _, id := range ids {
		if id == uuid.Nil {
			return domain.ErrNotFound
		}
	}
	return d.err
}

type contextAuthority struct {
	mu      sync.Mutex
	err     error
	members []uuid.UUID
}

func (a *contextAuthority) CheckParticipants(ctx context.Context, _ uuid.UUID, _ access.Resource, members []uuid.UUID) error {
	if err := requireExternalContext(ctx); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.members = append([]uuid.UUID(nil), members...)
	return a.err
}

type failingOutbox struct {
	target messaging.OutboxRepository
	fail   atomic.Bool
}

func (o *failingOutbox) Create(
	ctx context.Context,
	id, eventID, aggregateID, conversationID uuid.UUID,
	aggregateType, eventType string,
	version int64,
	payload []byte,
	now time.Time,
) error {
	if o.fail.Load() {
		return errors.New("injected outbox failure")
	}
	return o.target.Create(ctx, id, eventID, aggregateID, conversationID, aggregateType, eventType, version, payload, now)
}

type serviceFiles struct {
	mu            sync.Mutex
	clock         *manualClock
	bound         map[uuid.UUID]attachment.Attachment
	released      map[uuid.UUID]bool
	lostReply     bool
	bindErr       error
	releaseErr    error
	mime          string
	ownerOverride uuid.UUID
	purpose       string
	ready         bool
	afterBind     func()
	afterDownload func()
}

func (f *serviceFiles) Bind(ctx context.Context, actorID uuid.UUID, _ uuid.UUID, messageID uuid.UUID, r reservation.Reservation) (attachment.Binding, error) {
	if err := requireExternalContext(ctx); err != nil {
		return attachment.Binding{}, err
	}
	f.mu.Lock()
	if f.bindErr != nil {
		err := f.bindErr
		f.mu.Unlock()
		return attachment.Binding{}, err
	}
	a, ok := f.bound[r.BindOperationID]
	if !ok {
		var err error
		a, err = attachment.New(
			r.AttachmentID,
			messageID,
			r.FileID,
			uuid.New(),
			r.BindOperationID,
			r.ReleaseOperationID,
			"файл.pdf",
			f.mime,
			100,
			f.clock.Now(),
		)
		if err != nil {
			f.mu.Unlock()
			return attachment.Binding{}, err
		}
		f.bound[r.BindOperationID] = a
	}
	hook := f.afterBind
	f.afterBind = nil
	lost := f.lostReply
	f.lostReply = false
	f.mu.Unlock()
	if hook != nil {
		hook()
	}
	if lost {
		return attachment.Binding{}, errors.New("binding response lost")
	}
	owner := actorID
	if f.ownerOverride != uuid.Nil {
		owner = f.ownerOverride
	}
	return attachment.Binding{Attachment: a, OwnerIdentityID: owner, Purpose: f.purpose, Ready: f.ready}, nil
}

func (f *serviceFiles) ReleaseReserved(ctx context.Context, actor, conversationID, messageID uuid.UUID, r reservation.Reservation) (*attachment.Attachment, error) {
	receipt, err := f.Bind(ctx, actor, conversationID, messageID, r)
	if err != nil {
		return nil, err
	}
	a := receipt.Attachment
	if err := f.Release(ctx, a.FileID, a.BindingID, r.ReleaseOperationID); err != nil {
		return nil, err
	}
	return &a, nil
}

func (f *serviceFiles) Release(ctx context.Context, fileID, bindingID, operationID uuid.UUID) error {
	if err := requireExternalContext(ctx); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.releaseErr != nil {
		return f.releaseErr
	}
	for _, a := range f.bound {
		if a.FileID == fileID && a.BindingID == bindingID && a.ReleaseOperationID == operationID {
			f.released[bindingID] = true
			return nil
		}
	}
	return fmt.Errorf("%w: release scope differs", domain.ErrInvalid)
}

func (f *serviceFiles) Download(ctx context.Context, _ uuid.UUID, _ uuid.UUID, messageID uuid.UUID, a attachment.Attachment) (attachment.Download, error) {
	if err := requireExternalContext(ctx); err != nil {
		return attachment.Download{}, err
	}
	f.mu.Lock()
	stored, ok := f.bound[a.BindOperationID]
	valid := ok && stored.MessageID == messageID && stored.BindingID == a.BindingID && !f.released[a.BindingID]
	hook := f.afterDownload
	f.afterDownload = nil
	f.mu.Unlock()
	if !valid {
		return attachment.Download{}, domain.ErrNotFound
	}
	if hook != nil {
		hook()
	}
	return attachment.Download{URL: "https://files.test/" + a.ID.String(), ExpiresAt: f.clock.Now().Add(time.Hour)}, nil
}

type serviceFixture struct {
	db            *database
	clock         *manualClock
	auth          *serviceAuthorizer
	files         *serviceFiles
	identities    *identityDirectory
	contexts      *contextAuthority
	outbox        *failingOutbox
	conversations *conversationservice.Service
	messaging     *messaging.Service
	workflow      *messaging.SendWorkflow
	cleanup       *cleanupservice.Service
}

func newServiceFixture(t *testing.T) *serviceFixture {
	t.Helper()
	d := newDatabase(t)
	clock := &manualClock{at: d.now}
	auth := &serviceAuthorizer{denied: map[access.Action]error{}}
	files := &serviceFiles{
		clock:    clock,
		bound:    map[uuid.UUID]attachment.Attachment{},
		released: map[uuid.UUID]bool{},
		mime:     "application/pdf",
		purpose:  "message_attachment",
		ready:    true,
	}
	identities := &identityDirectory{}
	contexts := &contextAuthority{}
	outbox := &failingOutbox{target: d.outbox}
	workflow, err := messaging.NewSendWorkflow(
		d.conversations,
		d.messages,
		d.operations,
		d.views,
		d.receipts,
		outbox,
		d.tx,
		auth,
		files,
		clock,
		testIDs{},
		events.Encoder{},
		limits(),
	)
	requireError(t, err, nil)
	conversations, err := conversationservice.NewService(
		d.conversations,
		d.requests,
		d.views,
		d.receipts,
		outbox,
		d.tx,
		auth,
		identities,
		contexts,
		clock,
		testIDs{},
		events.Encoder{},
		requesthash.Hasher{},
		creationretry.Retry{MaxAttempts: 5},
		policy.Conversation{MaxParticipants: 10},
	)
	requireError(t, err, nil)
	messaging, err := messaging.NewService(
		d.conversations,
		d.messages,
		d.operations,
		d.receipts,
		d.reactions,
		d.views,
		d.jobs,
		outbox,
		d.tx,
		auth,
		files,
		workflow,
		creationretry.Retry{MaxAttempts: 5},
		clock,
		testIDs{},
		events.Encoder{},
		requesthash.Hasher{},
		limits(),
	)
	requireError(t, err, nil)
	schedule, err := cleanupretry.New(cleanupretry.Config{InitialDelay: time.Second, MaxDelay: time.Minute})
	requireError(t, err, nil)
	cleanup, err := cleanupservice.NewService(
		d.jobs,
		d.tx,
		files,
		clock,
		testIDs{},
		schedule,
		cleanupservice.Config{BatchSize: 10, Lease: time.Minute, OperationTimeout: time.Second, MaxAttempts: 3},
	)
	requireError(t, err, nil)
	return &serviceFixture{
		db:            d,
		clock:         clock,
		auth:          auth,
		files:         files,
		identities:    identities,
		contexts:      contexts,
		outbox:        outbox,
		conversations: conversations,
		messaging:     messaging,
		workflow:      workflow,
		cleanup:       cleanup,
	}
}

func (f *serviceFixture) context(t *testing.T) (*conversationdomain.Conversation, uuid.UUID, uuid.UUID) {
	t.Helper()
	owner, peer := uuid.New(), uuid.New()
	c, err := f.conversations.CreateContextConversation(t.Context(), owner, uuid.New(), uuid.New(), conversationdomain.Application, []uuid.UUID{peer})
	requireError(t, err, nil)
	return c, owner, peer
}

func (f *serviceFixture) send(t *testing.T, c *conversationdomain.Conversation, actor uuid.UUID, content string, files []uuid.UUID) (*sendoperation.Operation, readmodel.Message, int64) {
	t.Helper()
	current, err := f.db.conversations.GetByID(t.Context(), c.ID)
	requireError(t, err, nil)
	op, view, version, err := f.messaging.SendMessage(t.Context(), actor, c.ID, uuid.New(), current.Version, content, files, uuid.Nil)
	requireError(t, err, nil)
	return op, view, version
}
