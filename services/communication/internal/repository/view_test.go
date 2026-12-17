package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	conversationdomain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
)

func TestViewListMessages(t *testing.T) {
	d := newDatabase(t)
	c := d.storedConversation(t)
	sender := c.Participants[0].IdentityID
	for range 5 {
		d.send(t, c, sender, "text", nil)
	}

	for _, tt := range []struct {
		name       string
		before     int64
		after      int64
		limit      int
		sequences  []int64
		nextBefore int64
		nextAfter  int64
	}{
		{"latest", 0, 0, 2, []int64{4, 5}, 4, 0},
		{"older", 4, 0, 2, []int64{2, 3}, 2, 0},
		{"first", 2, 0, 2, []int64{1}, 0, 0},
		{"resume", 0, 1, 2, []int64{2, 3}, 0, 3},
		{"resume last", 0, 3, 2, []int64{4, 5}, 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			page, err := d.views.ListMessages(t.Context(), c.ID, sender, tt.before, tt.after, tt.limit)
			requireError(t, err, nil)
			if len(page.Messages) != len(tt.sequences) || page.NextBeforeSequence != tt.nextBefore || page.NextAfterSequence != tt.nextAfter {
				t.Fatalf("page: %+v", page)
			}

			for i, item := range page.Messages {
				if item.Message.Sequence != tt.sequences[i] {
					t.Fatalf("sequence=%d", item.Message.Sequence)
				}
			}
		})
	}
}

func TestViewMembershipVisibility(t *testing.T) {
	d := newDatabase(t)
	for _, name := range []string{"history starts at join, removal closes all views"} {
		t.Run(name, func(t *testing.T) {
			c := d.storedConversation(t)
			owner := c.Participants[0].IdentityID
			old := d.send(t, c, owner, "old", nil)
			added := uuid.New()
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				current, err := d.conversations.Lock(ctx, c.ID)
				if err != nil {
					return err
				}

				before := current.Version
				if err := current.AddParticipant(owner, added, before, policy.Conversation{MaxParticipants: 10}, d.now); err != nil {
					return err
				}

				return d.conversations.Update(ctx, current, before)
			}), nil)
			visible := d.sendWithAttachments(t, c, owner, 2)
			_, err := d.views.GetMessage(t.Context(), c.ID, added, old.ID)
			requireError(t, err, domain.ErrNotFound)
			page, err := d.views.ListMessages(t.Context(), c.ID, added, 0, 0, 10)
			requireError(t, err, nil)
			if len(page.Messages) != 1 || page.Messages[0].Message.ID != visible.ID || len(page.Messages[0].Message.Attachments) != 2 {
				t.Fatal("history boundary or attachments differ")
			}

			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				current, err := d.conversations.Lock(ctx, c.ID)
				if err != nil {
					return err
				}

				before := current.Version
				if err := current.RemoveParticipant(owner, added, before, d.now); err != nil {
					return err
				}

				return d.conversations.Update(ctx, current, before)
			}), nil)
			_, err = d.views.GetMessage(t.Context(), c.ID, added, visible.ID)
			requireError(t, err, domain.ErrNotFound)
			page, err = d.views.ListMessages(t.Context(), c.ID, added, 0, 0, 10)
			requireError(t, err, nil)
			if len(page.Messages) != 0 {
				t.Fatal("removed member can read")
			}

			conversations, err := d.views.ListConversations(t.Context(), added, true, 10, nil)
			requireError(t, err, nil)
			if len(conversations.Conversations) != 0 {
				t.Fatal("removed membership is listed")
			}
		})
	}
}

func TestViewListThread(t *testing.T) {
	d := newDatabase(t)
	c := d.storedConversation(t)
	sender := c.Participants[0].IdentityID
	root := d.send(t, c, sender, "root", nil)
	ref := root.Reference()
	d.send(t, c, sender, "unrelated", nil)
	reply := d.send(t, c, sender, "reply", &ref)
	nestedRef := reply.Reference()
	d.send(t, c, sender, "nested", &nestedRef)
	for _, tt := range []struct {
		name   string
		rootID uuid.UUID
		want   int
		err    error
	}{
		{"direct replies", root.ID, 1, nil},
		{"missing root", uuid.New(), 0, domain.ErrNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			page, err := d.views.ListThread(t.Context(), c.ID, sender, tt.rootID, 0, 10)
			requireError(t, err, tt.err)
			if tt.err == nil && (len(page.Messages) != tt.want || page.Messages[0].Message.ID != reply.ID) {
				t.Fatal("thread includes unrelated or indirect replies")
			}
		})
	}
}

func TestViewListConversations(t *testing.T) {
	d := newDatabase(t)
	actor := uuid.New()
	var all []*conversationdomain.Conversation
	for range 3 {
		c, err := conversationdomain.NewDirect(uuid.New(), actor, uuid.New(), d.now)
		requireError(t, err, nil)
		requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
			return d.conversations.Create(ctx, c, uuid.New(), "hash")
		}), nil)
		all = append(all, c)
	}

	hidden := all[0]
	before := hidden.Version
	_, err := hidden.ArchiveFor(actor, before, d.now)
	requireError(t, err, nil)
	requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
		return d.conversations.Update(ctx, hidden, before)
	}), nil)
	for _, tt := range []struct {
		name     string
		actor    uuid.UUID
		archived bool
		want     int
	}{
		{"visible", actor, false, 2},
		{"include archived", actor, true, 3},
		{"outsider", uuid.New(), true, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var cursor *readmodel.ConversationCursor
			seen := map[uuid.UUID]bool{}
			for {
				page, err := d.views.ListConversations(t.Context(), tt.actor, tt.archived, 1, cursor)
				requireError(t, err, nil)
				for _, item := range page.Conversations {
					if seen[item.ID] {
						t.Fatal("duplicate cursor row")
					}

					seen[item.ID] = true
				}

				if page.Next == nil {
					break
				}

				cursor = page.Next
			}

			if len(seen) != tt.want {
				t.Fatalf("count=%d", len(seen))
			}
		})
	}
}
