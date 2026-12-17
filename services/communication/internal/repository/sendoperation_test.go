package repository_test

import (
	"context"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/sendrecovery"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reservation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
)

func TestSendOperationUpdate(t *testing.T) {
	d := newDatabase(t)
	for _, tt := range []struct {
		name string
		late bool
	}{
		{"receipt after restart", false},
		{"late receipt after failure", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := d.storedConversation(t)
			r, err := reservation.New(uuid.New(), uuid.New(), uuid.New(), uuid.New())
			requireError(t, err, nil)
			op, err := sendoperation.New(
				uuid.New(),
				c.ID,
				c.Participants[0].IdentityID,
				uuid.New(),
				"stable-hash",
				"text",
				uuid.Nil,
				[]reservation.Reservation{r},
				limits(),
				d.now,
			)
			requireError(t, err, nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				return d.operations.Create(ctx, op)
			}), nil)
			loaded, err := d.operations.GetByID(t.Context(), op.ID)
			requireError(t, err, nil)
			if loaded.MessageID != op.MessageID || len(loaded.Reservations) != 1 || loaded.Reservations[0].BindOperationID != r.BindOperationID {
				t.Fatal("durable intent differs")
			}

			if tt.late {
				before := loaded.Version
				requireError(t, loaded.Fail("CLOSED", d.now), nil)
				requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
					return d.operations.Update(ctx, loaded, before)
				}), nil)
			}

			a, err := attachment.New(
				r.AttachmentID,
				op.MessageID,
				r.FileID,
				uuid.New(),
				r.BindOperationID,
				r.ReleaseOperationID,
				"файл.pdf",
				"application/pdf",
				42,
				d.now,
			)
			requireError(t, err, nil)
			before := loaded.Version
			_, err = loaded.RecordBinding(a, d.now)
			requireError(t, err, nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				return d.operations.Update(ctx, loaded, before)
			}), nil)
			loaded, err = d.operations.GetByID(t.Context(), op.ID)
			requireError(t, err, nil)
			if loaded.Reservations[0].Confirmed == nil || *loaded.Reservations[0].Confirmed != a {
				t.Fatal("binding receipt differs")
			}

			if tt.late {
				before := loaded.Version
				_, err := loaded.RecordReleased(a.FileID, a.BindingID, a.ReleaseOperationID, d.now)
				requireError(t, err, nil)
				requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
					return d.operations.Update(ctx, loaded, before)
				}), nil)
				loaded, err = d.operations.GetByID(t.Context(), op.ID)
				requireError(t, err, nil)
				if loaded.CleanupPending() || loaded.Content != "" || loaded.Status != sendoperation.Failed {
					t.Fatal("failed operation cleanup lost")
				}
			} else {
				requireError(t, loaded.Match(op.SenderID, c.ID, "changed"), domain.ErrOperationReused)
			}
		})
	}
}

func TestSendOperationLockRecoverable(t *testing.T) {
	d := newDatabase(t)
	for _, name := range []string{"skip locked, preserve full reservations"} {
		t.Run(name, func(t *testing.T) {
			c := d.storedConversation(t)
			var ids []uuid.UUID
			for range 2 {
				r, err := reservation.New(uuid.New(), uuid.New(), uuid.New(), uuid.New())
				requireError(t, err, nil)
				op, err := sendoperation.New(
					uuid.New(),
					c.ID,
					c.Participants[0].IdentityID,
					uuid.New(),
					"hash",
					"text",
					uuid.Nil,
					[]reservation.Reservation{r},
					limits(),
					d.now,
				)
				requireError(t, err, nil)
				requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
					return d.operations.Create(ctx, op)
				}), nil)
				ids = append(ids, op.ID)
			}

			err := d.tx.Do(t.Context(), func(ctx context.Context) error {
				first, err := d.operations.LockRecoverable(ctx, d.now, 1)
				if err != nil {
					return err
				}

				if len(first) != 1 || len(first[0].Reservations) != 1 {
					t.Fatal("incomplete queue aggregate")
				}

				other := make(chan error, 1)
				go func() {
					other <- d.tx.Do(t.Context(), func(secondCtx context.Context) error {
						second, err := d.operations.LockRecoverable(secondCtx, d.now, 2)
						if err != nil {
							return err
						}

						if len(second) != 1 || second[0].ID == first[0].ID {
							return domain.ErrConflict
						}

						return nil
					})
				}()
				return <-other
			})
			requireError(t, err, nil)
		})
	}
}

func TestSendOperationReleaseUnbound(t *testing.T) {
	for _, tc := range []struct {
		name    string
		changed bool
	}{{"durable cancellation without metadata", false}, {"changed reservation", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.storedConversation(t)
			r, err := reservation.New(uuid.New(), uuid.New(), uuid.New(), uuid.New())
			requireError(t, err, nil)
			op, err := sendoperation.New(uuid.New(), c.ID, c.Participants[0].IdentityID, uuid.New(), "cancelled-hash", "text", uuid.Nil, []reservation.Reservation{r}, limits(), d.now)
			requireError(t, err, nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.operations.Create(ctx, op) }), nil)
			before := op.Version
			requireError(t, op.Fail("FILE_REJECTED", d.now), nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.operations.Update(ctx, op, before) }), nil)
			if tc.changed {
				r.BindOperationID = uuid.New()
				requireError(t, op.ReleaseUnbound(r, d.now), domain.ErrOperationReused)
				return
			}
			before = op.Version
			requireError(t, op.ReleaseUnbound(r, d.now), nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.operations.Update(ctx, op, before) }), nil)
			loaded, err := d.operations.GetByID(t.Context(), op.ID)
			requireError(t, err, nil)
			if loaded.CleanupPending() || loaded.Reservations[0].Confirmed != nil || loaded.Reservations[0].Status != reservation.Released {
				t.Fatal("cancelled reservation was not persisted")
			}
		})
	}
}

func TestSendRecoveryClaim(t *testing.T) {
	for _, name := range []string{"claim batches once until retry delay"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.storedConversation(t)
			op, err := sendoperation.New(uuid.New(), c.ID, c.Participants[0].IdentityID, uuid.New(), "recovery-hash", "text", uuid.Nil, nil, limits(), d.now)
			requireError(t, err, nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.operations.Create(ctx, op) }), nil)
			clock := &manualClock{at: d.now.Add(2 * time.Minute)}
			recovery, err := sendrecovery.NewService(d.operations, d.tx, clock, sendrecovery.Config{BatchSize: 20, RetryDelay: time.Minute})
			requireError(t, err, nil)
			ids, err := recovery.Claim(t.Context())
			requireError(t, err, nil)
			if len(ids) != 1 || ids[0] != op.ID {
				t.Fatal("pending operation was not claimed")
			}
			ids, err = recovery.Claim(t.Context())
			requireError(t, err, nil)
			if len(ids) != 0 {
				t.Fatal("claimed operation was immediately claimed again")
			}
			loaded, err := d.operations.GetByID(t.Context(), op.ID)
			requireError(t, err, nil)
			if loaded.Version != op.Version+1 || loaded.Content != op.Content {
				t.Fatal("claim changed the send intent")
			}
			clock.Advance(2 * time.Minute)
			ids, err = recovery.Claim(t.Context())
			requireError(t, err, nil)
			if len(ids) != 1 {
				t.Fatal("abandoned operation was not reclaimable")
			}
		})
	}
}
