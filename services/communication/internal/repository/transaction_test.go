package repository_test

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	conversationdomain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
)

func TestMessageTransactionRollback(t *testing.T) {
	d := newDatabase(t)
	for _, name := range []string{"sequence, intent, message, receipt, outbox roll back together"} {
		t.Run(name, func(t *testing.T) {
			c := d.storedConversation(t)
			err := d.tx.Do(t.Context(), func(ctx context.Context) error {
				if _, err := d.storeText(ctx, c.ID, c.Participants[0].IdentityID, "rollback", nil); err != nil {
					return err
				}

				return domain.ErrConflict
			})
			requireError(t, err, domain.ErrConflict)
			got, err := d.conversations.GetByID(t.Context(), c.ID)
			requireError(t, err, nil)
			if got.NextSequence != 1 || got.Version != 1 {
				t.Fatal("sequence allocation escaped rollback")
			}

			var count int
			err = d.client.Executor(t.Context()).QueryRow(
				t.Context(),
				`
SELECT (SELECT count(*)
FROM public.messages)+(SELECT count(*)
FROM public.message_send_operations)+(SELECT count(*)
FROM public.conversation_read_receipts)+(SELECT count(*)
FROM public.outbox_messages)
`,
			).Scan(&count)
			requireError(t, err, nil)
			if count != 0 {
				t.Fatalf("partial writes after rollback=%d", count)
			}
		})
	}
}

func TestConcurrentDirectCreate(t *testing.T) {
	d := newDatabase(t)
	for _, name := range []string{"one canonical pair"} {
		t.Run(name, func(t *testing.T) {
			first, second := uuid.New(), uuid.New()
			start := make(chan struct{})
			errs := make(chan error, 2)
			for i := range 2 {
				go func(i int) {
					<-start
					a, b := first, second
					if i == 1 {
						a, b = b, a
					}

					c, err := conversationdomain.NewDirect(uuid.New(), a, b, d.now)
					if err == nil {
						err = d.tx.Do(t.Context(), func(ctx context.Context) error {
							return d.conversations.Create(ctx, c, uuid.New(), "hash")
						})
					}

					errs <- err
				}(i)
			}

			close(start)
			successes, duplicates := 0, 0
			for range 2 {
				err := <-errs
				if err == nil {
					successes++
				} else if errors.Is(err, domain.ErrAlreadyExists) {
					duplicates++
				} else {
					t.Fatal(err)
				}
			}

			if successes != 1 || duplicates != 1 {
				t.Fatalf("successes=%d duplicates=%d", successes, duplicates)
			}

			var roots, participants int
			requireError(
				t,
				d.client.Executor(t.Context()).QueryRow(
					t.Context(),
					`
SELECT (SELECT count(*)
FROM public.conversations),(SELECT count(*)
FROM public.conversation_participants)
`,
				).Scan(&roots, &participants),
				nil,
			)
			if roots != 1 || participants != 2 {
				t.Fatal("orphaned aggregate after race")
			}
		})
	}
}

func TestConcurrentSend(t *testing.T) {
	d := newDatabase(t)
	for _, name := range []string{"strict sequence and conversation partition"} {
		t.Run(name, func(t *testing.T) {
			c := d.storedConversation(t)
			sender := c.Participants[0].IdentityID
			var wg sync.WaitGroup
			errs := make(chan error, 8)
			sequences := make(chan int64, 8)
			for range 8 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					err := d.tx.Do(t.Context(), func(ctx context.Context) error {
						m, err := d.storeText(ctx, c.ID, sender, "concurrent", nil)
						if err == nil {
							sequences <- m.Sequence
						}

						return err
					})
					errs <- err
				}()
			}

			wg.Wait()
			close(errs)
			close(sequences)
			for err := range errs {
				requireError(t, err, nil)
			}

			numbers := []int64{}
			for seq := range sequences {
				numbers = append(numbers, seq)
			}

			sort.Slice(numbers, func(i, j int) bool {
				return numbers[i] < numbers[j]
			})
			for i, seq := range numbers {
				if seq != int64(i+1) {
					t.Fatal("sequence gap or duplicate")
				}
			}

			var count int
			requireError(
				t,
				d.client.Executor(t.Context()).QueryRow(t.Context(), `
SELECT count(*)
FROM public.outbox_messages
WHERE partition_key = $1
`, c.ID.String()).Scan(&count),
				nil,
			)
			if count != 8 {
				t.Fatal("events do not share conversation partition")
			}
		})
	}
}

func TestSendAfterCompositionChange(t *testing.T) {
	d := newDatabase(t)
	for _, tt := range []struct {
		name  string
		close bool
		want  error
	}{
		{"remove wins", false, domain.ErrForbidden},
		{"close wins", true, domain.ErrState},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := d.storedConversation(t)
			owner, peer := c.Participants[0].IdentityID, c.Participants[1].IdentityID
			changed := make(chan struct{})
			release := make(chan struct{})
			writer := make(chan error, 1)
			go func() {
				writer <- d.tx.Do(t.Context(), func(ctx context.Context) error {
					current, err := d.conversations.Lock(ctx, c.ID)
					if err != nil {
						return err
					}

					before := current.Version
					if tt.close {
						_, err = current.CloseToReadOnly(before, d.now)
					} else {
						err = current.RemoveParticipant(owner, peer, before, d.now)
					}

					if err != nil {
						return err
					}

					if err := d.conversations.Update(ctx, current, before); err != nil {
						return err
					}

					close(changed)
					<-release
					return nil
				})
			}()
			select {
			case <-changed:
			case err := <-writer:
				t.Fatal(err)
			case <-time.After(5 * time.Second):
				t.Fatal("composition writer timed out")
			}

			sending := make(chan error, 1)
			started := make(chan struct{})
			go func() {
				close(started)
				sending <- d.tx.Do(t.Context(), func(ctx context.Context) error {
					_, err := d.storeText(ctx, c.ID, peer, "blocked", nil)
					return err
				})
			}()
			<-started
			close(release)
			requireError(t, <-writer, nil)
			select {
			case err := <-sending:
				requireError(t, err, tt.want)
			case <-time.After(5 * time.Second):
				t.Fatal("sender timed out")
			}

			var count int
			requireError(
				t,
				d.client.Executor(t.Context()).QueryRow(t.Context(), `
SELECT count(*)
FROM public.messages
WHERE conversation_id = $1
`, c.ID).Scan(&count),
				nil,
			)
			if count != 0 {
				t.Fatal(fmt.Sprintf("send persisted after %s", tt.name))
			}
		})
	}
}
