package sendoperation

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reservation"
)

func sendPolicy() policy.Messaging {
	return policy.Messaging{
		AllowedFilePurposes: []string{"message_attachment"},
		MaxTextRunes:        4000,
		MaxAttachments:      10,
		MaxAttachmentBytes:  50 << 20,
		EditWindow:          24 * time.Hour,
		AllowedMIMETypes:    []string{"application/pdf"},
	}
}

func preparedSend(t *testing.T) (*Operation, attachment.Attachment, time.Time) {
	t.Helper()
	now := time.Now()
	r, err := reservation.New(uuid.New(), uuid.New(), uuid.New(), uuid.New())
	if err != nil {
		t.Fatal(err)
	}

	o, err := New(
		uuid.New(),
		uuid.New(),
		uuid.New(),
		uuid.New(),
		"hash",
		"text",
		uuid.Nil,
		[]reservation.Reservation{r},
		sendPolicy(),
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	a, err := attachment.New(
		r.AttachmentID,
		o.MessageID,
		r.FileID,
		uuid.New(),
		r.BindOperationID,
		r.ReleaseOperationID,
		"a.pdf",
		"application/pdf",
		100,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	return o, a, now
}

func TestNew(t *testing.T) {
	for _, tt := range []struct {
		name      string
		duplicate bool
		want      error
	}{
		{"unique reservations", false, nil},
		{"duplicate reservation", true, domain.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, _, now := preparedSend(t)
			files := o.Reservations
			if tt.duplicate {
				files = append(files, files[0])
			}
			_, err := New(uuid.New(), o.ConversationID, o.SenderID, o.MessageID, "hash", "text", uuid.Nil, files, sendPolicy(), now)
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}
		})
	}
}

func TestMatch(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*uuid.UUID, *uuid.UUID, *string)
		want   error
	}{
		{name: "same input"},
		{
			name: "different sender",
			change: func(s *uuid.UUID, _ *uuid.UUID, _ *string) {
				*s = uuid.New()
			},
			want: domain.ErrOperationReused,
		},
		{
			name: "different conversation",
			change: func(_ *uuid.UUID, c *uuid.UUID, _ *string) {
				*c = uuid.New()
			},
			want: domain.ErrOperationReused,
		},
		{
			name: "different payload",
			change: func(_ *uuid.UUID, _ *uuid.UUID, h *string) {
				*h = "different"
			},
			want: domain.ErrOperationReused,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, _, _ := preparedSend(t)
			sender, conv, hash := o.SenderID, o.ConversationID, o.RequestHash
			if tt.change != nil {
				tt.change(&sender, &conv, &hash)
			}

			if err := o.Match(sender, conv, hash); !errors.Is(err, tt.want) {
				t.Fatal(err)
			}
		})
	}
}

func TestRecordBinding(t *testing.T) {
	for _, tt := range []struct {
		name   string
		failed bool
		wrong  bool
		want   error
	}{
		{name: "pending receipt"},
		{name: "late receipt after failure", failed: true},
		{name: "foreign receipt", wrong: true, want: domain.ErrOperationReused},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, a, now := preparedSend(t)
			if tt.failed {
				if err := o.Fail("FILE_UNAVAILABLE", now); err != nil {
					t.Fatal(err)
				}
			}

			if tt.wrong {
				a.BindOperationID = uuid.New()
			}

			changed, err := o.RecordBinding(a, now)
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}

			if err == nil {
				if !changed || o.Reservations[0].Confirmed == nil {
					t.Fatal("binding receipt was lost")
				}

				version := o.Version
				changed, err = o.RecordBinding(a, now)
				if err != nil || changed || o.Version != version {
					t.Fatal("binding replay changed state")
				}

				if tt.failed && (o.Status != Failed || !o.CleanupPending()) {
					t.Fatal("late binding resurrected failed operation")
				}
			}
		})
	}
}

func TestMarkReady(t *testing.T) {
	for _, tt := range []struct {
		name      string
		bound     bool
		oversized bool
		want      error
	}{
		{"missing receipt", false, false, domain.ErrAttachmentsPending},
		{"confirmed", true, false, nil},
		{"too many bytes", true, true, domain.ErrLimit},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, a, now := preparedSend(t)
			if tt.oversized {
				a.SizeBytes = 50<<20 + 1
			}

			if tt.bound {
				if _, err := o.RecordBinding(a, now); err != nil {
					t.Fatal(err)
				}
			}

			err := o.MarkReady(sendPolicy(), now)
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}

			if err == nil && o.Status != Ready {
				t.Fatal("preparation did not complete")
			}

			if err != nil && o.Status != Preparing {
				t.Fatal("failed preparation became visible")
			}
		})
	}
}

func TestCommit(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*message.Message)
		want   error
	}{
		{name: "matching message"},
		{
			name: "different text",
			change: func(m *message.Message) {
				m.Content = "different"
			},
			want: domain.ErrOperationReused,
		},
		{
			name: "different file",
			change: func(m *message.Message) {
				m.Attachments[0].BindingID = uuid.New()
			},
			want: domain.ErrOperationReused,
		},
		{
			name: "future timestamp",
			change: func(m *message.Message) {
				m.CreatedAt = m.CreatedAt.Add(time.Hour)
			},
			want: domain.ErrOperationReused,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, a, now := preparedSend(t)
			if _, err := o.RecordBinding(a, now); err != nil {
				t.Fatal(err)
			}

			if err := o.MarkReady(sendPolicy(), now); err != nil {
				t.Fatal(err)
			}

			m, err := message.New(o.MessageID, o.ConversationID, o.SenderID, 4, o.Content, nil, []attachment.Attachment{a}, sendPolicy(), now)
			if err != nil {
				t.Fatal(err)
			}

			if tt.change != nil {
				tt.change(m)
			}

			err = o.Commit(m, now)
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}

			if err == nil && (o.Status != Sent || o.Content != "" || o.MessageSequence != 4) {
				t.Fatal("commit result differs")
			}
		})
	}
}

func TestFail(t *testing.T) {
	for _, tt := range []struct {
		name string
		code string
		want error
	}{
		{"safe code", "FILE_UNAVAILABLE", nil},
		{"raw infrastructure message", "postgres://password", domain.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, _, now := preparedSend(t)
			err := o.Fail(tt.code, now)
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}

			if err == nil {
				if o.Content != "" || o.Status != Failed || !o.CleanupPending() {
					t.Fatal("failed send lost compensation intent")
				}

				if err := o.MarkReady(sendPolicy(), now); !errors.Is(err, domain.ErrState) {
					t.Fatal("failed operation can send")
				}
			}
		})
	}
}

func TestRecordReleased(t *testing.T) {
	for _, tt := range []struct {
		name  string
		wrong bool
		want  error
	}{
		{"stable release", false, nil},
		{"foreign release", true, domain.ErrOperationReused},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, a, now := preparedSend(t)
			if err := o.Fail("CLOSED", now); err != nil {
				t.Fatal(err)
			}

			if _, err := o.RecordBinding(a, now); err != nil {
				t.Fatal(err)
			}

			operation := a.ReleaseOperationID
			if tt.wrong {
				operation = uuid.New()
			}

			changed, err := o.RecordReleased(a.FileID, a.BindingID, operation, now)
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}

			if err == nil {
				if !changed || o.CleanupPending() {
					t.Fatal("release not recorded")
				}

				changed, err = o.RecordReleased(a.FileID, a.BindingID, operation, now)
				if err != nil || changed {
					t.Fatal("release is not idempotent")
				}
			}
		})
	}
}

func TestRecordBindingReadyReplay(t *testing.T) {
	for _, tt := range []struct {
		name      string
		different bool
		released  bool
		want      error
	}{
		{name: "ready receipt replay"}, {name: "different ready binding", different: true, want: domain.ErrOperationReused}, {name: "late receipt after compensation", released: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, a, now := preparedSend(t)
			_, err := o.RecordBinding(a, now)
			if err != nil {
				t.Fatal(err)
			}
			if tt.released {
				if err := o.Fail("CLOSED", now); err != nil {
					t.Fatal(err)
				}
				if _, err := o.ConfirmRelease(a, now); err != nil {
					t.Fatal(err)
				}
			} else if err := o.MarkReady(sendPolicy(), now); err != nil {
				t.Fatal(err)
			}
			before := o.Version
			if tt.different {
				a.BindingID = uuid.New()
			}
			changed, err := o.RecordBinding(a, now)
			if !errors.Is(err, tt.want) || changed || o.Version != before {
				t.Fatalf("receipt replay %t: %v", changed, err)
			}
		})
	}
}

func TestConfirmRelease(t *testing.T) {
	for _, tt := range []struct {
		name    string
		bound   bool
		foreign bool
		want    error
	}{
		{name: "resolve lost binding receipt"}, {name: "confirmed binding", bound: true}, {name: "foreign receipt", foreign: true, want: domain.ErrOperationReused},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, a, now := preparedSend(t)
			if tt.bound {
				if _, err := o.RecordBinding(a, now); err != nil {
					t.Fatal(err)
				}
			}
			if err := o.Fail("CLOSED", now); err != nil {
				t.Fatal(err)
			}
			before := o.Version
			if tt.foreign {
				a.ReleaseOperationID = uuid.New()
			}
			changed, err := o.ConfirmRelease(a, now)
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}
			if err != nil {
				if o.Version != before {
					t.Fatal("invalid receipt mutated operation")
				}
				return
			}
			if !changed || o.CleanupPending() {
				t.Fatal("release not recorded")
			}
			before = o.Version
			changed, err = o.ConfirmRelease(a, now)
			if err != nil || changed || o.Version != before {
				t.Fatal("release receipt replay mutated operation")
			}
		})
	}
}
