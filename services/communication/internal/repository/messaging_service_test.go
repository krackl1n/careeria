package repository_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func TestEditMessageService(t *testing.T) {
	for _, tt := range []struct {
		name     string
		foreign  bool
		expired  bool
		conflict bool
		want     apperr.Kind
	}{
		{name: "author edit retains attachment"},
		{name: "foreign author", foreign: true, want: apperr.Forbidden},
		{name: "edit window expired", expired: true, want: apperr.FailedPrecondition},
		{name: "stale message version", conflict: true, want: apperr.Aborted},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, peer := f.context(t)
			_, sent, version := f.send(t, c, owner, "original", []uuid.UUID{uuid.New()})
			actor := owner
			if tt.foreign {
				actor = peer
			}

			if tt.expired {
				f.clock.Advance(24 * time.Hour)
			}

			expected := sent.Message.Version
			if tt.conflict {
				expected++
			}

			result, _, err := f.messaging.EditMessage(t.Context(), actor, c.ID, sent.Message.ID, version, expected, "edited")
			if tt.want != "" {
				requireCategory(t, err, tt.want)
				stored, err := f.db.messages.GetByID(t.Context(), sent.Message.ID)
				requireError(t, err, nil)
				if stored.Content != "original" {
					t.Fatal("rejected edit persisted")
				}

				return
			}

			requireError(t, err, nil)
			if result.Message.Content != "edited" || result.Message.Status != message.Edited || len(result.Message.Attachments) != 1 {
				t.Fatal("edit projection differs")
			}
		})
	}
}

func TestDeleteMessageService(t *testing.T) {
	for _, name := range []string{"tombstone and durable cleanup, repeat emits nothing"} {
		t.Run(name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, _ := f.context(t)
			_, sent, version := f.send(t, c, owner, "secret", []uuid.UUID{uuid.New(), uuid.New()})
			deleted, version, err := f.messaging.DeleteMessage(t.Context(), owner, c.ID, sent.Message.ID, version, sent.Message.Version)
			requireError(t, err, nil)
			if deleted.Message.Content != "" || len(deleted.Message.Attachments) != 0 || deleted.Message.Status != message.SoftDeleted {
				t.Fatal("deleted content retained")
			}
			_, sameVersion, err := f.messaging.DeleteMessage(t.Context(), owner, c.ID, sent.Message.ID, version, sent.Message.Version)
			requireError(t, err, nil)
			if sameVersion != version {
				t.Fatal("delete replay changed root")
			}

			var events, jobs int
			requireError(
				t,
				f.db.client.Executor(t.Context()).QueryRow(
					t.Context(),
					`SELECT (SELECT count(*) FROM public.outbox_messages WHERE event_type='MessageDeleted'),(SELECT count(*) FROM public.attachment_cleanup_jobs)`,
				).Scan(&events, &jobs),
				nil,
			)
			if events != 1 || jobs != 2 {
				t.Fatal("delete duplicated events or cleanup")
			}
		})
	}
}

func TestMarkMessagesAsReadService(t *testing.T) {
	for _, name := range []string{"monotonic, one event per advancement"} {
		t.Run(name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, peer := f.context(t)
			_, first, _ := f.send(t, c, owner, "first", nil)
			_, second, version := f.send(t, c, owner, "second", nil)
			receipt, version, err := f.messaging.MarkMessagesAsRead(t.Context(), peer, c.ID, second.Message.ID, version)
			requireError(t, err, nil)
			if receipt.LastReadSequence != 2 {
				t.Fatal("read watermark differs")
			}

			for _, target := range []uuid.UUID{second.Message.ID, first.Message.ID} {
				got, sameVersion, err := f.messaging.MarkMessagesAsRead(t.Context(), peer, c.ID, target, version)
				requireError(t, err, nil)
				if got.LastReadSequence != 2 || sameVersion != version {
					t.Fatal("read moved backward or emitted duplicate change")
				}
			}

			var count int
			requireError(
				t,
				f.db.client.Executor(t.Context()).QueryRow(t.Context(), `SELECT count(*) FROM public.outbox_messages WHERE event_type='MessagesRead'`).Scan(&count),
				nil,
			)
			if count != 1 {
				t.Fatal("read replay emitted event")
			}
		})
	}
}

func TestAddReactionService(t *testing.T) {
	for _, tt := range []struct {
		name string
		code string
		want apperr.Kind
	}{
		{name: "reaction and idempotent time", code: "LIKE"},
		{name: "unknown catalog code", code: "UNCONFIGURED", want: apperr.InvalidArgument},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, peer := f.context(t)
			_, sent, version := f.send(t, c, owner, "text", nil)
			first, version, err := f.messaging.AddReaction(t.Context(), peer, c.ID, sent.Message.ID, tt.code, version)
			if tt.want != "" {
				requireCategory(t, err, tt.want)
				return
			}

			requireError(t, err, nil)
			f.clock.Advance(time.Second)
			again, sameVersion, err := f.messaging.AddReaction(t.Context(), peer, c.ID, sent.Message.ID, tt.code, version)
			requireError(t, err, nil)
			if !again.CreatedAt.Equal(first.CreatedAt) || sameVersion != version {
				t.Fatal("idempotent reaction changed metadata")
			}

			view, err := f.messaging.GetMessage(t.Context(), peer, c.ID, sent.Message.ID)
			requireError(t, err, nil)
			if len(view.Reactions) != 1 || view.Reactions[0].Count != 1 {
				t.Fatal("reaction count differs")
			}
		})
	}
}

func TestRemoveReactionService(t *testing.T) {
	for _, name := range []string{"only own triple and repeated remove"} {
		t.Run(name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, peer := f.context(t)
			_, sent, version := f.send(t, c, owner, "text", nil)
			_, version, err := f.messaging.AddReaction(t.Context(), owner, c.ID, sent.Message.ID, "LIKE", version)
			requireError(t, err, nil)
			_, version, err = f.messaging.AddReaction(t.Context(), peer, c.ID, sent.Message.ID, "LIKE", version)
			requireError(t, err, nil)
			for i := range 2 {
				changed, nextVersion, err := f.messaging.RemoveReaction(t.Context(), peer, c.ID, sent.Message.ID, "LIKE", version)
				requireError(t, err, nil)
				if changed != (i == 0) {
					t.Fatal("reaction remove replay differs")
				}

				version = nextVersion
			}

			view, err := f.messaging.GetMessage(t.Context(), owner, c.ID, sent.Message.ID)
			requireError(t, err, nil)
			if len(view.Reactions) != 1 || view.Reactions[0].Count != 1 || !view.Reactions[0].ReactedByMe {
				t.Fatal("peer removed another identity's reaction")
			}
		})
	}
}

func TestMessagingReadVisibilityService(t *testing.T) {
	for _, name := range []string{"join boundary, scoped replies, list and thread"} {
		t.Run(name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, _ := f.context(t)
			_, old, version := f.send(t, c, owner, "old", nil)
			added := uuid.New()
			_, err := f.conversations.AddParticipant(t.Context(), owner, c.ID, added, version)
			requireError(t, err, nil)
			_, visible, version := f.send(t, c, owner, "visible", nil)
			_, err = f.messaging.GetMessage(t.Context(), added, c.ID, old.Message.ID)
			requireCategory(t, err, apperr.NotFound)
			_, _, _, err = f.messaging.SendMessage(t.Context(), added, c.ID, uuid.New(), version, "hidden reply", nil, old.Message.ID)
			requireCategory(t, err, apperr.NotFound)
			_, reply, _, err := f.messaging.SendMessage(t.Context(), added, c.ID, uuid.New(), version, "reply", nil, visible.Message.ID)
			requireError(t, err, nil)
			page, err := f.messaging.ListMessages(t.Context(), added, c.ID, 0, 0, 10)
			requireError(t, err, nil)
			if len(page.Messages) != 2 || page.Messages[0].Message.ID != visible.Message.ID {
				t.Fatal("old history exposed")
			}

			thread, err := f.messaging.ListThreadMessages(t.Context(), added, c.ID, visible.Message.ID, 0, 10)
			requireError(t, err, nil)
			if len(thread.Messages) != 1 || thread.Messages[0].Message.ID != reply.Message.ID {
				t.Fatal("thread differs")
			}
		})
	}
}

func TestGetAttachmentDownloadURLService(t *testing.T) {
	for _, tt := range []struct {
		name    string
		remove  bool
		deleted bool
	}{
		{name: "current member"},
		{name: "membership removed during signing", remove: true},
		{name: "message deleted during signing", deleted: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, peer := f.context(t)
			_, sent, _ := f.send(t, c, owner, "file", []uuid.UUID{uuid.New()})
			if tt.remove || tt.deleted {
				f.files.afterDownload = func() {
					current, err := f.db.conversations.GetByID(t.Context(), c.ID)
					requireError(t, err, nil)
					if tt.remove {
						_, err = f.conversations.RemoveParticipant(t.Context(), owner, c.ID, peer, current.Version)
					} else {
						_, _, err = f.messaging.DeleteMessage(t.Context(), owner, c.ID, sent.Message.ID, current.Version, sent.Message.Version)
					}

					requireError(t, err, nil)
				}
			}

			link, err := f.messaging.GetAttachmentDownloadURL(t.Context(), peer, c.ID, sent.Message.ID, sent.Message.Attachments[0].ID)
			if tt.remove {
				requireCategory(t, err, apperr.NotFound)
			} else if tt.deleted {
				requireCategory(t, err, apperr.FailedPrecondition)
			} else {
				requireError(t, err, nil)
				if link.URL == "" || !link.ExpiresAt.After(f.clock.Now()) {
					t.Fatal("download link is not current")
				}
			}
		})
	}
}
