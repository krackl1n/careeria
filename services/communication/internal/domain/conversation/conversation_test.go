package conversation

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/participant"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
)

func contextConversation(t *testing.T) (*Conversation, uuid.UUID, uuid.UUID, time.Time) {
	t.Helper()
	owner, member := uuid.New(), uuid.New()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c, err := NewContext(
		uuid.New(),
		uuid.New(),
		owner,
		Application,
		[]uuid.UUID{owner, member},
		policy.Conversation{MaxParticipants: 5},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	return c, owner, member, now
}

func TestNewDirect(t *testing.T) {
	for _, tt := range []struct {
		name string
		same bool
		want error
	}{
		{"two identities", false, nil},
		{"same identity", true, domain.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			first, second := uuid.New(), uuid.New()
			if tt.same {
				second = first
			}

			c, err := NewDirect(uuid.New(), first, second, time.Now())
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}

			if err == nil && (len(c.Participants) != 2 || c.NextSequence != 1 || c.Version != 1 || !c.DirectPair.Contains(first) || !c.DirectPair.Contains(second)) {
				t.Fatal("invalid direct conversation")
			}
		})
	}
}

func TestNewContext(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*Type, *[]uuid.UUID, *policy.Conversation, uuid.UUID)
		want   error
	}{
		{name: "valid"},
		{
			name: "creator is included automatically",
			change: func(_ *Type, m *[]uuid.UUID, _ *policy.Conversation, _ uuid.UUID) {
				*m = (*m)[1:]
			},
		},
		{
			name: "duplicate",
			change: func(_ *Type, m *[]uuid.UUID, _ *policy.Conversation, _ uuid.UUID) {
				*m = append(*m, (*m)[0])
			},
			want: domain.ErrInvalid,
		},
		{
			name: "direct context",
			change: func(k *Type, _ *[]uuid.UUID, _ *policy.Conversation, _ uuid.UUID) {
				*k = Direct
			},
			want: domain.ErrInvalid,
		},
		{
			name: "bounded members",
			change: func(_ *Type, m *[]uuid.UUID, l *policy.Conversation, _ uuid.UUID) {
				l.MaxParticipants = 2
				*m = append(*m, uuid.New())
			},
			want: domain.ErrLimit,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			owner := uuid.New()
			members := []uuid.UUID{owner, uuid.New()}
			kind := Interview
			limits := policy.Conversation{MaxParticipants: 5}
			if tt.change != nil {
				tt.change(&kind, &members, &limits, owner)
			}

			c, err := NewContext(uuid.New(), uuid.New(), owner, kind, members, limits, time.Now())
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}

			if err == nil {
				p, _ := c.Participant(owner)
				if p.Role != participant.Owner {
					t.Fatal("creator has no ownership")
				}
			}
		})
	}
}

func TestAllocateSequence(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*Conversation, uuid.UUID, *int64, *time.Time)
		want   error
	}{
		{name: "active"},
		{
			name: "stale version",
			change: func(_ *Conversation, _ uuid.UUID, v *int64, _ *time.Time) {
				*v = 2
			},
			want: domain.ErrConflict,
		},
		{
			name: "read only",
			change: func(c *Conversation, _ uuid.UUID, _ *int64, _ *time.Time) {
				c.Status = ReadOnly
			},
			want: domain.ErrState,
		},
		{
			name: "removed",
			change: func(c *Conversation, _ uuid.UUID, _ *int64, _ *time.Time) {
				c.Participants[0].Status = participant.Removed
			},
			want: domain.ErrForbidden,
		},
		{
			name: "overflow",
			change: func(c *Conversation, _ uuid.UUID, _ *int64, _ *time.Time) {
				c.NextSequence = math.MaxInt64
			},
			want: domain.ErrLimit,
		},
		{
			name: "old time",
			change: func(_ *Conversation, _ uuid.UUID, _ *int64, now *time.Time) {
				*now = now.Add(-time.Second)
			},
			want: domain.ErrInvalid,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, owner, _, now := contextConversation(t)
			expected := int64(1)
			if tt.change != nil {
				tt.change(c, owner, &expected, &now)
			}

			before := *c
			sequence, err := c.AllocateSequence(owner, expected, now)
			if !errors.Is(err, tt.want) {
				t.Fatalf("allocate: %v", err)
			}

			if err != nil && !reflect.DeepEqual(before, *c) {
				t.Fatal("failed allocation mutated conversation")
			}

			if err == nil {
				if sequence != 1 || c.NextSequence != 2 || c.Version != 2 {
					t.Fatal("wrong sequence")
				}

				next, err := c.AllocateSequence(owner, c.Version, now)
				if err != nil || next != 2 {
					t.Fatalf("next sequence %d: %v", next, err)
				}
			}
		})
	}
}

func TestAddParticipant(t *testing.T) {
	for _, tt := range []struct {
		name     string
		prepare  func(*testing.T, *Conversation, uuid.UUID, uuid.UUID, time.Time)
		asMember bool
		max      int
		want     error
	}{
		{name: "joins current sequence"},
		{name: "member cannot manage", asMember: true, want: domain.ErrForbidden},
		{name: "bounded retained membership", max: 2, want: domain.ErrLimit},
		{
			name: "removed cannot rejoin",
			prepare: func(t *testing.T, c *Conversation, owner, id uuid.UUID, now time.Time) {
				if err := c.AddParticipant(owner, id, c.Version, policy.Conversation{MaxParticipants: 5}, now); err != nil {
					t.Fatal(err)
				}

				if err := c.RemoveParticipant(owner, id, c.Version, now); err != nil {
					t.Fatal(err)
				}
			},
			want: domain.ErrParticipantRemoved,
		},
		{
			name: "direct fixed composition",
			prepare: func(_ *testing.T, c *Conversation, _, _ uuid.UUID, _ time.Time) {
				c.Type = Direct
			},
			want: domain.ErrDirectComposition,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, owner, member, now := contextConversation(t)
			if _, err := c.AllocateSequence(owner, c.Version, now); err != nil {
				t.Fatal(err)
			}

			id := uuid.New()
			if tt.prepare != nil {
				tt.prepare(t, c, owner, id, now)
			}

			actor := owner
			if tt.asMember {
				actor = member
			}

			max := tt.max
			if max == 0 {
				max = 5
			}

			err := c.AddParticipant(actor, id, c.Version, policy.Conversation{MaxParticipants: max}, now)
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}

			if err == nil {
				p, _ := c.Participant(id)
				if p.VisibleFromSequence != 2 || !errors.Is(p.RequireSequence(1), domain.ErrBeforeMembership) || p.RequireSequence(2) != nil {
					t.Fatal("history before joining is visible")
				}
			}
		})
	}
}

func TestRemoveParticipant(t *testing.T) {
	for _, tt := range []struct {
		name  string
		owner bool
		want  error
	}{
		{"remove member", false, nil},
		{"last owner", true, domain.ErrLastOwner},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, owner, member, now := contextConversation(t)
			target := member
			if tt.owner {
				target = owner
			}

			err := c.RemoveParticipant(owner, target, c.Version, now)
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}

			if err == nil {
				if _, err := c.RequireRead(member); !errors.Is(err, domain.ErrForbidden) {
					t.Fatal("removed member can read")
				}

				if _, err := c.AllocateSequence(member, c.Version, now); !errors.Is(err, domain.ErrForbidden) {
					t.Fatal("removed member can write")
				}
			}
		})
	}
}

func TestArchiveFor(t *testing.T) {
	for _, tt := range []struct {
		name     string
		readonly bool
	}{
		{"active", false},
		{"read only", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, owner, member, now := contextConversation(t)
			if tt.readonly {
				c.Status = ReadOnly
			}

			changed, err := c.ArchiveFor(owner, c.Version, now)
			if err != nil || !changed {
				t.Fatalf("archive: %v", err)
			}

			other, _ := c.Participant(member)
			if !other.ArchivedAt.IsZero() {
				t.Fatal("archive affected another member")
			}

			if !tt.readonly {
				if _, err := c.AllocateSequence(member, c.Version, now); err != nil {
					t.Fatal(err)
				}
			}

			p, _ := c.Participant(owner)
			if p.ArchivedAt.IsZero() {
				t.Fatal("message unarchived conversation")
			}

			changed, err = c.ArchiveFor(owner, c.Version, now)
			if err != nil || changed {
				t.Fatal("archive is not idempotent")
			}
		})
	}
}

func TestUnarchiveFor(t *testing.T) {
	for _, tt := range []struct {
		name     string
		archived bool
		want     bool
	}{
		{"hidden", true, true},
		{"already visible", false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, owner, _, now := contextConversation(t)
			if tt.archived {
				if _, err := c.ArchiveFor(owner, c.Version, now); err != nil {
					t.Fatal(err)
				}
			}

			changed, err := c.UnarchiveFor(owner, c.Version, now)
			if err != nil || changed != tt.want {
				t.Fatal(err)
			}

			p, _ := c.Participant(owner)
			if !p.ArchivedAt.IsZero() {
				t.Fatal("archive remains")
			}
		})
	}
}

func TestCloseToReadOnly(t *testing.T) {
	for _, tt := range []struct {
		name    string
		status  Status
		want    error
		changed bool
	}{
		{"active", Active, nil, true},
		{"already closed", ReadOnly, nil, false},
		{"globally archived", Archived, domain.ErrState, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, owner, _, now := contextConversation(t)
			c.Status = tt.status
			changed, err := c.CloseToReadOnly(c.Version, now)
			if !errors.Is(err, tt.want) || changed != tt.changed {
				t.Fatalf("%t %v", changed, err)
			}

			if err == nil {
				if _, err := c.RequireRead(owner); err != nil {
					t.Fatal(err)
				}

				if err := c.GuardMessageChange(owner, c.Version, now); !errors.Is(err, domain.ErrState) {
					t.Fatal("closed conversation allows content change")
				}

				if err := c.GuardInteraction(owner, c.Version, now); err != nil {
					t.Fatal("closed conversation prevents read watermark")
				}
			}
		})
	}
}
