package repository_test

import (
	"context"
	"testing"

	"github.com/krackl1n/careeria/services/communication/internal/domain/reaction"
)

func TestReactionCreate(t *testing.T) {
	d := newDatabase(t)
	for _, name := range []string{"unique triple and independent identities"} {
		t.Run(name, func(t *testing.T) {
			c := d.storedConversation(t)
			m := d.send(t, c, c.Participants[0].IdentityID, "text", nil)
			for i := range 2 {
				entity, err := reaction.New(m.ID, c.Participants[0].IdentityID, "LIKE", limits(), d.now)
				requireError(t, err, nil)
				var created bool
				err = d.tx.Do(t.Context(), func(ctx context.Context) error {
					created, err = d.reactions.Create(ctx, entity)
					return err
				})
				requireError(t, err, nil)
				if created != (i == 0) {
					t.Fatal("reaction duplicate changed result")
				}
			}

			entity, err := reaction.New(m.ID, c.Participants[1].IdentityID, "LIKE", limits(), d.now)
			requireError(t, err, nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				_, err := d.reactions.Create(ctx, entity)
				return err
			}), nil)
			view, err := d.views.GetMessage(t.Context(), c.ID, c.Participants[0].IdentityID, m.ID)
			requireError(t, err, nil)
			if len(view.Reactions) != 1 || view.Reactions[0].Count != 2 || !view.Reactions[0].ReactedByMe {
				t.Fatal("reaction summary multiplied rows")
			}
		})
	}
}

func TestReactionDelete(t *testing.T) {
	d := newDatabase(t)
	for _, name := range []string{"only selected identity and idempotent retry"} {
		t.Run(name, func(t *testing.T) {
			c := d.storedConversation(t)
			m := d.send(t, c, c.Participants[0].IdentityID, "text", nil)
			owner := c.Participants[0].IdentityID
			other := c.Participants[1].IdentityID
			for _, id := range []int{0, 1} {
				r, err := reaction.New(m.ID, c.Participants[id].IdentityID, "LIKE", limits(), d.now)
				requireError(t, err, nil)
				requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
					_, err := d.reactions.Create(ctx, r)
					return err
				}), nil)
			}

			for i := range 2 {
				var changed bool
				err := d.tx.Do(t.Context(), func(ctx context.Context) error {
					var err error
					changed, err = d.reactions.Delete(ctx, m.ID, owner, "LIKE")
					return err
				})
				requireError(t, err, nil)
				if changed != (i == 0) {
					t.Fatal("reaction deletion is not idempotent")
				}
			}

			view, err := d.views.GetMessage(t.Context(), c.ID, other, m.ID)
			requireError(t, err, nil)
			if len(view.Reactions) != 1 || view.Reactions[0].Count != 1 || !view.Reactions[0].ReactedByMe {
				t.Fatal("another identity's reaction was deleted")
			}
		})
	}
}
