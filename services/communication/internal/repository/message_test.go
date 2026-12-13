package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachmentcleanup"
	messagedomain "github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func TestMessageUpdate(t *testing.T) {
	d := newDatabase(t)
	for _, tt := range []struct {
		name      string
		immutable bool
		stale     bool
		want      error
	}{
		{name: "edit"},
		{name: "stale version", stale: true, want: domain.ErrConflict},
		{name: "immutable sequence", immutable: true, want: domain.ErrConflict},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := d.storedConversation(t)
			m := d.send(t, c, c.Participants[0].IdentityID, "original", nil)
			expected := m.Version
			requireError(t, m.Edit(m.SenderID, expected, "edited", limits(), d.now), nil)
			if tt.immutable {
				m.Sequence++
			}

			if tt.stale {
				expected = 2
				m.Version = 3
			}

			err := d.tx.Do(t.Context(), func(ctx context.Context) error {
				return d.messages.Update(ctx, m, expected)
			})
			requireError(t, err, tt.want)
			got, err := d.messages.GetByID(t.Context(), m.ID)
			requireError(t, err, nil)
			if tt.want == nil {
				if got.Content != "edited" || got.Status != messagedomain.Edited || got.Version != 2 {
					t.Fatal("edit lost")
				}
			} else if got.Content != "original" || got.Version != 1 {
				t.Fatal("failed edit persisted")
			}
		})
	}
}

func TestMessageSoftDelete(t *testing.T) {
	d := newDatabase(t)
	for _, name := range []string{"content, attachments and cleanup are atomic"} {
		t.Run(name, func(t *testing.T) {
			c := d.storedConversation(t)
			m := d.sendWithAttachments(t, c, c.Participants[0].IdentityID, 2)
			got, err := d.messages.GetByID(t.Context(), m.ID)
			requireError(t, err, nil)
			if len(got.Attachments) != 2 {
				t.Fatal("attachments lost on read")
			}

			before := got.Version
			detached, err := got.SoftDelete(got.SenderID, before, d.now)
			requireError(t, err, nil)
			err = d.tx.Do(t.Context(), func(ctx context.Context) error {
				if err := d.messages.Update(ctx, got, before); err != nil {
					return err
				}

				jobs := make([]*attachmentcleanup.Job, 0, len(detached))
				for _, a := range detached {
					j, err := attachmentcleanup.New(
						uuid.New(),
						m.ID,
						a.FileID,
						a.BindingID,
						a.BindOperationID,
						a.ReleaseOperationID,
						"MESSAGE_DELETED",
						d.now,
						d.now,
					)
					if err != nil {
						return err
					}

					jobs = append(jobs, j)
				}

				return d.jobs.CreateMany(ctx, jobs)
			})
			requireError(t, err, nil)
			got, err = d.messages.GetByID(t.Context(), m.ID)
			requireError(t, err, nil)
			if got.Content != "" || len(got.Attachments) != 0 || got.Status != messagedomain.SoftDeleted {
				t.Fatal("deleted content retained")
			}

			var count int
			err = d.client.Executor(t.Context()).QueryRow(t.Context(), `
SELECT count(*)
FROM public.attachment_cleanup_jobs
WHERE message_id = $1
`, m.ID).Scan(&count)
			requireError(t, err, nil)
			if count != 2 {
				t.Fatal("cleanup receipt lost")
			}
		})
	}
}

func TestMessageReplyScope(t *testing.T) {
	d := newDatabase(t)
	for _, name := range []string{"cross-conversation reply is rejected"} {
		t.Run(name, func(t *testing.T) {
			first, second := d.storedConversation(t), d.storedConversation(t)
			foreign := d.send(t, first, first.Participants[0].IdentityID, "foreign", nil)
			err := d.tx.Do(t.Context(), func(ctx context.Context) error {
				_, err := d.storeText(
					ctx,
					second.ID,
					second.Participants[0].IdentityID,
					"reply",
					&messagedomain.Reference{ID: foreign.ID, ConversationID: second.ID, Sequence: 1},
				)
				return err
			})
			requireError(t, err, repository.ErrInvalid)
		})
	}
}
