package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	conversationdomain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/directpair"
	"github.com/krackl1n/careeria/services/communication/internal/domain/participant"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func TestConversationCreate(t *testing.T) {
	d := newDatabase(t)
	for _, tt := range []struct {
		name    string
		direct  bool
		invalid bool
		want    error
	}{
		{name: "context"},
		{name: "canonical direct pair", direct: true},
		{name: "child failure rolls back root", invalid: true, want: repository.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			first, second := uuid.New(), uuid.New()
			var c *conversationdomain.Conversation
			var err error
			if tt.direct {
				c, err = conversationdomain.NewDirect(uuid.New(), first, second, d.now)
			} else {
				c, err = conversationdomain.NewContext(
					uuid.New(),
					uuid.New(),
					first,
					conversationdomain.Application,
					[]uuid.UUID{first, second},
					policy.Conversation{MaxParticipants: 10},
					d.now,
				)
			}

			requireError(t, err, nil)
			if tt.invalid {
				c.Participants[1].Role = participant.Role("INVALID")
			}

			requestID := uuid.New()
			err = d.tx.Do(t.Context(), func(ctx context.Context) error {
				return d.conversations.Create(ctx, c, requestID, "hash")
			})
			requireError(t, err, tt.want)
			got, err := d.conversations.GetByID(t.Context(), c.ID)
			if tt.invalid {
				requireError(t, err, domain.ErrNotFound)
				return
			}

			requireError(t, err, nil)
			if got.ID != c.ID || got.Type != c.Type || got.ContextID != c.ContextID || got.Version != 1 || len(got.Participants) != 2 {
				t.Fatal("aggregate round trip differs")
			}

			id, hash, err := d.requests.GetConversation(t.Context(), requestID)
			requireError(t, err, nil)
			if id != c.ID || hash != "hash" {
				t.Fatal("creation receipt differs")
			}

			if tt.direct {
				pair, err := directpair.New(second, first)
				requireError(t, err, nil)
				same, err := d.conversations.GetByPair(t.Context(), pair)
				requireError(t, err, nil)
				if same.ID != c.ID {
					t.Fatal("canonical pair differs")
				}
			}
		})
	}
}

func TestConversationUpdate(t *testing.T) {
	d := newDatabase(t)
	for _, tt := range []struct {
		name   string
		change func(*testing.T, *conversationdomain.Conversation)
		want   error
	}{
		{
			name: "archive",
			change: func(t *testing.T, c *conversationdomain.Conversation) {
				_, err := c.ArchiveFor(c.Participants[0].IdentityID, c.Version, d.now)
				requireError(t, err, nil)
			},
		},
		{
			name: "stale version",
			change: func(_ *testing.T, c *conversationdomain.Conversation) {
				c.Version = 3
			},
			want: domain.ErrConflict,
		},
		{
			name: "immutable context",
			change: func(_ *testing.T, c *conversationdomain.Conversation) {
				c.ContextID = uuid.New()
				c.Version++
			},
			want: domain.ErrConflict,
		},
		{
			name: "omitted membership",
			change: func(_ *testing.T, c *conversationdomain.Conversation) {
				c.Participants = c.Participants[:1]
				c.Version++
			},
			want: domain.ErrConflict,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := d.storedConversation(t)
			expected := c.Version
			tt.change(t, c)
			if tt.name == "stale version" {
				expected = 2
			}

			err := d.tx.Do(t.Context(), func(ctx context.Context) error {
				return d.conversations.Update(ctx, c, expected)
			})
			requireError(t, err, tt.want)
			got, err := d.conversations.GetByID(t.Context(), c.ID)
			requireError(t, err, nil)
			if tt.want != nil && got.Version != 1 {
				t.Fatal("failed save changed version")
			}

			if tt.want == nil && got.Version != 2 {
				t.Fatal("save lost version")
			}
		})
	}
}

func TestConversationRemovedMembership(t *testing.T) {
	d := newDatabase(t)
	for _, name := range []string{"history boundary and retained removal"} {
		t.Run(name, func(t *testing.T) {
			c := d.storedConversation(t)
			owner := c.Participants[0].IdentityID
			d.send(t, c, owner, "old", nil)
			added := uuid.New()
			err := d.tx.Do(t.Context(), func(ctx context.Context) error {
				current, err := d.conversations.Lock(ctx, c.ID)
				if err != nil {
					return err
				}

				before := current.Version
				if err := current.AddParticipant(owner, added, before, policy.Conversation{MaxParticipants: 10}, d.now); err != nil {
					return err
				}

				return d.conversations.Update(ctx, current, before)
			})
			requireError(t, err, nil)
			loaded, err := d.conversations.GetByID(t.Context(), c.ID)
			requireError(t, err, nil)
			p, err := loaded.Participant(added)
			requireError(t, err, nil)
			if p.VisibleFromSequence != 2 {
				t.Fatal("joining boundary lost")
			}

			before := loaded.Version
			requireError(t, loaded.RemoveParticipant(owner, added, before, d.now), nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				return d.conversations.Update(ctx, loaded, before)
			}), nil)
			loaded, err = d.conversations.GetByID(t.Context(), c.ID)
			requireError(t, err, nil)
			before = loaded.Version
			for i := range loaded.Participants {
				if loaded.Participants[i].IdentityID == added {
					loaded.Participants[i].Status = participant.Active
					loaded.Participants[i].RemovedAt = time.Time{}
				}
			}

			loaded.Version++
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				return d.conversations.Update(ctx, loaded, before)
			}), domain.ErrConflict)
			got, err := d.conversations.GetByID(t.Context(), c.ID)
			requireError(t, err, nil)
			p, err = got.Participant(added)
			requireError(t, err, nil)
			if p.Status != participant.Removed || got.Version != before {
				t.Fatal("removed participant rejoined")
			}
		})
	}
}
