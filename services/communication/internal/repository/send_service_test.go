package repository_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func TestSendMessageService(t *testing.T) {
	for _, tt := range []struct {
		name  string
		text  string
		files int
		stale bool
		want  apperr.Kind
	}{
		{name: "text", text: "Сообщение"},
		{name: "files only", files: 2},
		{name: "empty", want: apperr.InvalidArgument},
		{name: "stale admission version", text: "text", stale: true, want: apperr.Aborted},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, _ := f.context(t)
			ids := make([]uuid.UUID, tt.files)
			for i := range ids {
				ids[i] = uuid.New()
			}

			expected := c.Version
			if tt.stale {
				expected++
			}

			op, view, version, err := f.messaging.SendMessage(t.Context(), owner, c.ID, uuid.New(), expected, tt.text, ids, uuid.Nil)
			if tt.want != "" {
				requireCategory(t, err, tt.want)
				var count int
				requireError(
					t,
					f.db.client.Executor(t.Context()).QueryRow(t.Context(), `SELECT count(*) FROM public.messages`).Scan(&count),
					nil,
				)
				if count != 0 {
					t.Fatal("rejected send was visible")
				}

				return
			}

			requireError(t, err, nil)
			if op.Status != sendoperation.Sent || view.Message == nil || view.Message.Sequence != 1 || version != 2 || len(view.Message.Attachments) != tt.files {
				t.Fatal("send result differs")
			}

			receipt, err := f.db.receipts.Get(t.Context(), c.ID, owner)
			requireError(t, err, nil)
			if receipt.LastReadSequence != 1 {
				t.Fatal("sender watermark was not advanced")
			}
		})
	}
}

func TestSendMessageRecoveryService(t *testing.T) {
	for _, tt := range []struct {
		name          string
		files         bool
		lost          bool
		outbox        bool
		authorization bool
	}{
		{name: "lost File response", files: true, lost: true},
		{name: "outbox rollback", outbox: true},
		{name: "authorization outage after bindings", files: true, authorization: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, _ := f.context(t)
			key := uuid.New()
			var files []uuid.UUID
			if tt.files {
				files = []uuid.UUID{uuid.New()}
			}

			f.files.lostReply = tt.lost
			f.outbox.fail.Store(tt.outbox)
			if tt.authorization {
				f.files.afterBind = func() {
					f.auth.Deny(access.SendMessage, errors.New("authorization offline"))
				}
			}
			_, _, _, err := f.messaging.SendMessage(t.Context(), owner, c.ID, key, c.Version, "text", files, uuid.Nil)
			requireCategory(t, err, apperr.Unavailable)
			durable, err := f.db.operations.GetByID(t.Context(), key)
			requireError(t, err, nil)
			if durable.Status == sendoperation.Sent {
				t.Fatal("failed transaction reported durable sent")
			}

			plannedID := durable.MessageID
			current, err := f.db.conversations.GetByID(t.Context(), c.ID)
			requireError(t, err, nil)
			if current.NextSequence != 1 {
				t.Fatal("failure consumed sequence")
			}

			f.outbox.fail.Store(false)
			f.auth.Deny(access.SendMessage, nil)
			if files == nil {
				files = []uuid.UUID{}
			}

			op, view, version, err := f.messaging.SendMessage(t.Context(), owner, c.ID, key, c.Version+100, "text", files, uuid.Nil)
			requireError(t, err, nil)
			if op.Status != sendoperation.Sent || op.MessageID != plannedID || view.Message.Sequence != 1 || version != 2 {
				t.Fatal("recovery changed intent or sequence")
			}

			again, _, _, err := f.messaging.SendMessage(t.Context(), owner, c.ID, key, 1, "text", files, uuid.Nil)
			requireError(t, err, nil)
			if again.MessageID != plannedID {
				t.Fatal("replay duplicated message")
			}
			_, _, _, err = f.messaging.SendMessage(t.Context(), owner, c.ID, key, 1, "different", files, uuid.Nil)
			requireCategory(t, err, apperr.AlreadyExists)
			var count int
			requireError(
				t,
				f.db.client.Executor(t.Context()).QueryRow(t.Context(), `SELECT count(*) FROM public.outbox_messages WHERE event_type='MessageSent'`).Scan(&count),
				nil,
			)
			if count != 1 {
				t.Fatal("MessageSent duplicated")
			}

			if tt.files {
				f.files.mu.Lock()
				bound := len(f.files.bound)
				f.files.mu.Unlock()
				if bound != 1 {
					t.Fatal("File replay created extra binding")
				}
			}
		})
	}
}

func TestConcurrentSendMessageService(t *testing.T) {
	for _, name := range []string{"same operation commits once"} {
		t.Run(name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, _ := f.context(t)
			key, fileID := uuid.New(), uuid.New()
			var wg sync.WaitGroup
			errs := make(chan error, 2)
			ids := make(chan uuid.UUID, 2)
			for range 2 {
				wg.Go(func() {
					op, _, _, err := f.messaging.SendMessage(t.Context(), owner, c.ID, key, c.Version, "concurrent", []uuid.UUID{fileID}, uuid.Nil)
					errs <- err
					if err == nil {
						ids <- op.MessageID
					}
				})
			}

			wg.Wait()
			close(errs)
			close(ids)
			for err := range errs {
				requireError(t, err, nil)
			}

			unique := map[uuid.UUID]bool{}
			for id := range ids {
				unique[id] = true
			}

			if len(unique) != 1 {
				t.Fatal("same operation produced different messages")
			}

			var count int
			requireError(
				t,
				f.db.client.Executor(t.Context()).QueryRow(t.Context(), `SELECT count(*) FROM public.messages`).Scan(&count),
				nil,
			)
			if count != 1 {
				t.Fatal("concurrent send duplicated message")
			}
		})
	}
}

func TestPreparedSendAccessLossService(t *testing.T) {
	for _, tt := range []struct {
		name   string
		close  bool
		remove bool
		revoke bool
		mime   bool
	}{
		{name: "conversation closed while binding", close: true},
		{name: "sender removed while binding", remove: true},
		{name: "right revoked while binding", revoke: true},
		{name: "MIME policy rejects metadata", mime: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, peer := f.context(t)
			if tt.mime {
				f.files.mime = "text/plain"
			}

			f.files.afterBind = func() {
				if tt.revoke {
					f.auth.Deny(access.SendMessage, domain.ErrForbidden)
					return
				}

				current, err := f.db.conversations.GetByID(t.Context(), c.ID)
				requireError(t, err, nil)
				if tt.close {
					_, err = f.conversations.CloseConversationToReadOnly(t.Context(), owner, c.ID, current.Version)
				}

				if tt.remove {
					_, err = f.conversations.RemoveParticipant(t.Context(), owner, c.ID, peer, current.Version)
				}

				requireError(t, err, nil)
			}

			op, view, _, err := f.messaging.SendMessage(t.Context(), peer, c.ID, uuid.New(), c.Version, "text", []uuid.UUID{uuid.New()}, uuid.Nil)
			requireError(t, err, nil)
			if op.Status != sendoperation.Failed || op.CleanupPending() || view.Message != nil {
				t.Fatal("rejected prepared send was visible or leaked binding")
			}

			current, err := f.db.conversations.GetByID(t.Context(), c.ID)
			requireError(t, err, nil)
			if current.NextSequence != 1 {
				t.Fatal("rejected prepared send consumed sequence")
			}

			f.files.mu.Lock()
			bound, released := len(f.files.bound), len(f.files.released)
			f.files.mu.Unlock()
			if bound != 1 || released != 1 {
				t.Fatal("failed intent did not release its binding")
			}
		})
	}
}

func TestGetSendOperationService(t *testing.T) {
	for _, name := range []string{"only sender can inspect intent"} {
		t.Run(name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, peer := f.context(t)
			op, _, _ := f.send(t, c, owner, "text", nil)
			got, view, _, err := f.messaging.GetSendOperation(t.Context(), owner, c.ID, op.ID)
			requireError(t, err, nil)
			if got.ID != op.ID || view.Message == nil {
				t.Fatal("operation result unavailable")
			}
			_, _, _, err = f.messaging.GetSendOperation(t.Context(), peer, c.ID, op.ID)
			requireCategory(t, err, apperr.NotFound)
		})
	}
}

func TestPreparedFileScopeService(t *testing.T) {
	for _, tt := range []struct {
		name     string
		foreign  bool
		purpose  bool
		notReady bool
	}{
		{name: "foreign file owner", foreign: true},
		{name: "unexpected file purpose", purpose: true},
		{name: "unready file", notReady: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, _ := f.context(t)
			if tt.foreign {
				f.files.ownerOverride = uuid.New()
			}

			if tt.purpose {
				f.files.purpose = "candidate_resume"
			}

			if tt.notReady {
				f.files.ready = false
			}

			op, view, _, err := f.messaging.SendMessage(t.Context(), owner, c.ID, uuid.New(), c.Version, "text", []uuid.UUID{uuid.New()}, uuid.Nil)
			requireError(t, err, nil)
			if op.Status != sendoperation.Failed || op.FailureCode != "FILE_SCOPE_REJECTED" || op.CleanupPending() || view.Message != nil {
				t.Fatal("file scope rejection was not persisted with compensation")
			}
		})
	}
}
