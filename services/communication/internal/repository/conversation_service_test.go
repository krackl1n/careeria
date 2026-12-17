package repository_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	conversationdomain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/participant"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func requireCategory(t *testing.T, err error, want apperr.Kind) {
	t.Helper()
	var app *apperr.Error
	if !errors.As(err, &app) || app.Category() != string(want) {
		t.Fatalf("application error = %v, want %s", err, want)
	}
}

func TestCreateDirectConversationService(t *testing.T) {
	for _, name := range []string{"replay keys and canonical pair survive closing"} {
		t.Run(name, func(t *testing.T) {
			f := newServiceFixture(t)
			actor, peer := uuid.New(), uuid.New()
			firstKey, secondKey := uuid.New(), uuid.New()
			c, err := f.conversations.CreateDirectConversation(t.Context(), actor, firstKey, peer)
			requireError(t, err, nil)
			for _, key := range []uuid.UUID{firstKey, secondKey} {
				same, err := f.conversations.CreateDirectConversation(t.Context(), actor, key, peer)
				requireError(t, err, nil)
				if same.ID != c.ID {
					t.Fatal("canonical pair was duplicated")
				}
			}
			_, err = f.conversations.CreateDirectConversation(t.Context(), actor, secondKey, uuid.New())
			requireCategory(t, err, apperr.AlreadyExists)
			closed, err := f.conversations.CloseConversationToReadOnly(t.Context(), actor, c.ID, c.Version)
			requireError(t, err, nil)
			same, err := f.conversations.CreateDirectConversation(t.Context(), actor, uuid.New(), peer)
			requireError(t, err, nil)
			if same.ID != closed.ID || same.Status != conversationdomain.ReadOnly {
				t.Fatal("replay reopened closed direct")
			}

			var count int
			requireError(
				t,
				f.db.client.Executor(t.Context()).QueryRow(
					t.Context(),
					`SELECT count(*) FROM public.outbox_messages WHERE aggregate_id=$1 AND event_type='ConversationCreated'`,
					c.ID,
				).Scan(&count),
				nil,
			)
			if count != 1 {
				t.Fatal("creation event duplicated")
			}
		})
	}
}

func TestConcurrentCreateDirectService(t *testing.T) {
	for _, name := range []string{"one conversation, both operation aliases"} {
		t.Run(name, func(t *testing.T) {
			f := newServiceFixture(t)
			actor, peer := uuid.New(), uuid.New()
			var wg sync.WaitGroup
			ids := make(chan uuid.UUID, 2)
			errs := make(chan error, 2)
			for range 2 {
				wg.Go(func() {
					c, err := f.conversations.CreateDirectConversation(t.Context(), actor, uuid.New(), peer)
					errs <- err
					if err == nil {
						ids <- c.ID
					}
				})
			}

			wg.Wait()
			close(ids)
			close(errs)
			for err := range errs {
				requireError(t, err, nil)
			}

			unique := map[uuid.UUID]bool{}
			for id := range ids {
				unique[id] = true
			}

			if len(unique) != 1 {
				t.Fatal("direct race duplicated root")
			}

			var count int
			requireError(
				t,
				f.db.client.Executor(t.Context()).QueryRow(t.Context(), `SELECT count(*) FROM public.conversation_creation_requests`).Scan(&count),
				nil,
			)
			if count != 2 {
				t.Fatal("canonical pair alias was not recorded")
			}
		})
	}
}

func TestCreateContextConversationService(t *testing.T) {
	for _, tt := range []struct {
		name        string
		denied      bool
		unavailable bool
		want        apperr.Kind
	}{
		{name: "creator included and input order canonical"},
		{name: "context denied", denied: true, want: apperr.Forbidden},
		{name: "identity unavailable", unavailable: true, want: apperr.Unavailable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newServiceFixture(t)
			owner, peer, other := uuid.New(), uuid.New(), uuid.New()
			key, contextID := uuid.New(), uuid.New()
			if tt.denied {
				f.contexts.err = domain.ErrForbidden
			}

			if tt.unavailable {
				f.identities.err = errors.New("identity offline")
			}

			c, err := f.conversations.CreateContextConversation(t.Context(), owner, key, contextID, conversationdomain.Interview, []uuid.UUID{peer, other})
			if tt.want != "" {
				requireCategory(t, err, tt.want)
				var count int
				requireError(
					t,
					f.db.client.Executor(t.Context()).QueryRow(t.Context(), `SELECT count(*) FROM public.conversations`).Scan(&count),
					nil,
				)
				if count != 0 {
					t.Fatal("denied creation wrote root")
				}

				return
			}

			requireError(t, err, nil)
			p, err := c.Participant(owner)
			requireError(t, err, nil)
			if p.Role != participant.Owner || len(c.Participants) != 3 {
				t.Fatal("initial composition differs")
			}

			replay, err := f.conversations.CreateContextConversation(t.Context(), owner, key, contextID, conversationdomain.Interview, []uuid.UUID{other, owner, peer})
			requireError(t, err, nil)
			if replay.ID != c.ID {
				t.Fatal("canonical composition replay duplicated root")
			}
		})
	}
}

func TestAddParticipantService(t *testing.T) {
	for _, tt := range []struct {
		name     string
		asMember bool
		want     apperr.Kind
	}{
		{name: "owner adds"},
		{name: "member cannot manage", asMember: true, want: apperr.Forbidden},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, peer := f.context(t)
			f.send(t, c, owner, "old", nil)
			current, err := f.db.conversations.GetByID(t.Context(), c.ID)
			requireError(t, err, nil)
			actor := owner
			if tt.asMember {
				actor = peer
			}

			id := uuid.New()
			updated, err := f.conversations.AddParticipant(t.Context(), actor, c.ID, id, current.Version)
			if tt.want != "" {
				requireCategory(t, err, tt.want)
				return
			}

			requireError(t, err, nil)
			p, err := updated.Participant(id)
			requireError(t, err, nil)
			if p.VisibleFromSequence != 2 {
				t.Fatal("new member received old history")
			}
		})
	}
}

func TestRemoveParticipantService(t *testing.T) {
	for _, name := range []string{"no rejoin and immediate local revoke"} {
		t.Run(name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, peer := f.context(t)
			removed, err := f.conversations.RemoveParticipant(t.Context(), owner, c.ID, peer, c.Version)
			requireError(t, err, nil)
			_, _, err = f.conversations.GetConversation(t.Context(), peer, c.ID)
			requireCategory(t, err, apperr.NotFound)
			_, err = f.conversations.AddParticipant(t.Context(), owner, c.ID, peer, removed.Version)
			requireCategory(t, err, apperr.FailedPrecondition)
		})
	}
}

func TestArchiveConversationForMeService(t *testing.T) {
	for _, name := range []string{"personal, explicit, idempotent"} {
		t.Run(name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, peer := f.context(t)
			archived, err := f.conversations.ArchiveConversationForMe(t.Context(), owner, c.ID, c.Version)
			requireError(t, err, nil)
			_, _, version := f.send(t, c, peer, "new", nil)
			again, err := f.conversations.ArchiveConversationForMe(t.Context(), owner, c.ID, version)
			requireError(t, err, nil)
			if again.Version != version {
				t.Fatal("archive replay changed version")
			}

			p, err := again.Participant(owner)
			requireError(t, err, nil)
			if p.ArchivedAt.IsZero() {
				t.Fatal("send cleared personal archive")
			}

			p, err = archived.Participant(peer)
			requireError(t, err, nil)
			if !p.ArchivedAt.IsZero() {
				t.Fatal("archive affected peer")
			}

			page, err := f.conversations.ListMyConversations(t.Context(), owner, false, 10, nil)
			requireError(t, err, nil)
			if len(page.Conversations) != 0 {
				t.Fatal("hidden conversation listed")
			}

			page, err = f.conversations.ListMyConversations(t.Context(), owner, true, 10, nil)
			requireError(t, err, nil)
			if len(page.Conversations) != 1 {
				t.Fatal("include archived ignored")
			}
		})
	}
}

func TestUnarchiveConversationForMeService(t *testing.T) {
	for _, tt := range []struct {
		name    string
		archive bool
	}{
		{"hidden", true},
		{"already visible", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, _ := f.context(t)
			before := c.Version
			if tt.archive {
				var err error
				c, err = f.conversations.ArchiveConversationForMe(t.Context(), owner, c.ID, c.Version)
				requireError(t, err, nil)
				before = c.Version
			}

			restored, err := f.conversations.UnarchiveConversationForMe(t.Context(), owner, c.ID, before)
			requireError(t, err, nil)
			p, err := restored.Participant(owner)
			requireError(t, err, nil)
			if !p.ArchivedAt.IsZero() {
				t.Fatal("unarchive failed")
			}

			if !tt.archive && restored.Version != before {
				t.Fatal("idempotent unarchive changed version")
			}
		})
	}
}

func TestCloseConversationService(t *testing.T) {
	for _, name := range []string{"readable, no writes, one close event"} {
		t.Run(name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, _ := f.context(t)
			closed, err := f.conversations.CloseConversationToReadOnly(t.Context(), owner, c.ID, c.Version)
			requireError(t, err, nil)
			same, err := f.conversations.CloseConversationToReadOnly(t.Context(), owner, c.ID, closed.Version)
			requireError(t, err, nil)
			if same.Version != closed.Version {
				t.Fatal("close repeated")
			}
			_, _, err = f.conversations.GetConversation(t.Context(), owner, c.ID)
			requireError(t, err, nil)
			_, _, _, err = f.messaging.SendMessage(t.Context(), owner, c.ID, uuid.New(), closed.Version, "blocked", nil, uuid.Nil)
			requireCategory(t, err, apperr.FailedPrecondition)
		})
	}
}
