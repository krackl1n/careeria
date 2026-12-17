package message

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
)

func messagingPolicy() policy.Messaging {
	return policy.Messaging{
		AllowedFilePurposes: []string{"message_attachment"},
		MaxTextRunes:        4000,
		MaxAttachments:      10,
		MaxAttachmentBytes:  50 << 20,
		EditWindow:          24 * time.Hour,
		AllowedMIMETypes:    []string{"application/pdf"},
		EmojiCodes:          []string{"LIKE"},
	}
}

func confirmedAttachment(messageID uuid.UUID, now time.Time) attachment.Attachment {
	return attachment.Attachment{
		ID:                 uuid.New(),
		MessageID:          messageID,
		FileID:             uuid.New(),
		BindingID:          uuid.New(),
		BindOperationID:    uuid.New(),
		ReleaseOperationID: uuid.New(),
		FileName:           "Резюме.pdf",
		SizeBytes:          1,
		MIMEType:           "application/pdf",
		CreatedAt:          now,
	}
}

func TestNew(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(uuid.UUID, uuid.UUID, *string, **Reference, *[]attachment.Attachment, time.Time)
		want   error
	}{
		{name: "text"},
		{
			name: "unicode limit",
			change: func(_, _ uuid.UUID, s *string, _ **Reference, _ *[]attachment.Attachment, _ time.Time) {
				*s = strings.Repeat("я", 4000)
			},
		},
		{
			name: "above limit",
			change: func(_, _ uuid.UUID, s *string, _ **Reference, _ *[]attachment.Attachment, _ time.Time) {
				*s = strings.Repeat("я", 4001)
			},
			want: domain.ErrLimit,
		},
		{
			name: "empty",
			change: func(_, _ uuid.UUID, s *string, _ **Reference, _ *[]attachment.Attachment, _ time.Time) {
				*s = "  \n"
			},
			want: domain.ErrInvalid,
		},
		{
			name: "invalid utf8",
			change: func(_, _ uuid.UUID, s *string, _ **Reference, _ *[]attachment.Attachment, _ time.Time) {
				*s = string([]byte{255})
			},
			want: domain.ErrInvalid,
		},
		{
			name: "attachment only",
			change: func(id, _ uuid.UUID, s *string, _ **Reference, a *[]attachment.Attachment, now time.Time) {
				*s = ""
				*a = []attachment.Attachment{confirmedAttachment(id, now)}
			},
		},
		{
			name: "bytes over limit",
			change: func(id, _ uuid.UUID, _ *string, _ **Reference, a *[]attachment.Attachment, now time.Time) {
				f := confirmedAttachment(id, now)
				f.SizeBytes = 50<<20 + 1
				*a = []attachment.Attachment{f}
			},
			want: domain.ErrLimit,
		},
		{
			name: "duplicate file",
			change: func(id, _ uuid.UUID, _ *string, _ **Reference, a *[]attachment.Attachment, now time.Time) {
				f := confirmedAttachment(id, now)
				*a = []attachment.Attachment{f, f}
			},
			want: domain.ErrInvalid,
		},

		{
			name: "attachment count",
			change: func(id, _ uuid.UUID, _ *string, _ **Reference, files *[]attachment.Attachment, now time.Time) {
				for range 11 {
					*files = append(*files, confirmedAttachment(id, now))
				}
			},
			want: domain.ErrLimit,
		},
		{
			name: "reused binding",
			change: func(id, _ uuid.UUID, _ *string, _ **Reference, files *[]attachment.Attachment, now time.Time) {
				first, second := confirmedAttachment(id, now), confirmedAttachment(id, now)
				second.BindingID = first.BindingID
				*files = []attachment.Attachment{first, second}
			},
			want: domain.ErrInvalid,
		},
		{
			name: "wrong MIME",
			change: func(id, _ uuid.UUID, _ *string, _ **Reference, a *[]attachment.Attachment, now time.Time) {
				f := confirmedAttachment(id, now)
				f.MIMEType = "text/plain"
				*a = []attachment.Attachment{f}
			},
			want: domain.ErrInvalid,
		},
		{
			name: "valid reply",
			change: func(_, conv uuid.UUID, _ *string, r **Reference, _ *[]attachment.Attachment, _ time.Time) {
				*r = &Reference{ID: uuid.New(), ConversationID: conv, Sequence: 1}
			},
		},
		{
			name: "cross conversation reply",
			change: func(_, _ uuid.UUID, _ *string, r **Reference, _ *[]attachment.Attachment, _ time.Time) {
				*r = &Reference{ID: uuid.New(), ConversationID: uuid.New(), Sequence: 1}
			},
			want: domain.ErrInvalid,
		},
		{
			name: "self reply",
			change: func(id, conv uuid.UUID, _ *string, r **Reference, _ *[]attachment.Attachment, _ time.Time) {
				*r = &Reference{ID: id, ConversationID: conv, Sequence: 1}
			},
			want: domain.ErrInvalid,
		},
		{
			name: "future reply",
			change: func(_, conv uuid.UUID, _ *string, r **Reference, _ *[]attachment.Attachment, _ time.Time) {
				*r = &Reference{ID: uuid.New(), ConversationID: conv, Sequence: 3}
			},
			want: domain.ErrInvalid,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			id, conv := uuid.New(), uuid.New()
			now := time.Now()
			text := "hello"
			var reply *Reference
			var files []attachment.Attachment
			if tt.change != nil {
				tt.change(id, conv, &text, &reply, &files, now)
			}

			m, err := New(id, conv, uuid.New(), 2, text, reply, files, messagingPolicy(), now)
			if !errors.Is(err, tt.want) {
				t.Fatalf("New: %v", err)
			}

			if err == nil && (m.Version != 1 || m.Status != Sent || m.Sequence != 2) {
				t.Fatal("invalid message")
			}
		})
	}
}

func TestEdit(t *testing.T) {
	for _, tt := range []struct {
		name    string
		age     time.Duration
		other   bool
		deleted bool
		version int64
		want    error
	}{
		{name: "inside window", age: 24*time.Hour - time.Nanosecond, version: 1},
		{name: "deadline", age: 24 * time.Hour, version: 1, want: domain.ErrEditExpired},
		{name: "foreign author", other: true, version: 1, want: domain.ErrForbidden},
		{name: "deleted", deleted: true, version: 1, want: domain.ErrState},
		{name: "stale version", version: 2, want: domain.ErrConflict},
	} {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			sender := uuid.New()
			m, err := New(uuid.New(), uuid.New(), sender, 1, "original", nil, nil, messagingPolicy(), now)
			if err != nil {
				t.Fatal(err)
			}

			if tt.other {
				sender = uuid.New()
			}

			if tt.deleted {
				m.Status = SoftDeleted
			}

			before := *m
			err = m.Edit(sender, tt.version, "changed", messagingPolicy(), now.Add(tt.age))
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}

			if err != nil && !reflect.DeepEqual(before, *m) {
				t.Fatal("failed edit mutated message")
			}

			if err == nil && (m.Content != "changed" || m.Version != 2 || m.Status != Edited) {
				t.Fatal("edit was not applied")
			}
		})
	}
}

func TestSoftDelete(t *testing.T) {
	for _, tt := range []struct {
		name  string
		other bool
		want  error
	}{
		{"author", false, nil},
		{"foreign author", true, domain.ErrForbidden},
	} {
		t.Run(tt.name, func(t *testing.T) {
			id, conv, sender := uuid.New(), uuid.New(), uuid.New()
			now := time.Now()
			a := confirmedAttachment(id, now)
			m, err := New(id, conv, sender, 1, "secret", nil, []attachment.Attachment{a}, messagingPolicy(), now)
			if err != nil {
				t.Fatal(err)
			}

			actor := sender
			if tt.other {
				actor = uuid.New()
			}

			detached, err := m.SoftDelete(actor, 1, now)
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}

			if err == nil {
				if m.Content != "" || len(m.Attachments) != 0 || m.Status != SoftDeleted || len(detached) != 1 || detached[0] != a {
					t.Fatal("deletion lost binding or retained content")
				}

				again, err := m.SoftDelete(actor, 1, now)
				if err != nil || len(again) != 0 || m.Version != 2 {
					t.Fatal("repeat deletion changed state")
				}

				if err := m.Edit(sender, m.Version, "resurrect", messagingPolicy(), now); !errors.Is(err, domain.ErrState) {
					t.Fatal("deleted content was restored")
				}
			}
		})
	}
}
