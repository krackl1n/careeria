package repository_test

import (
	"context"
	"sync"
	"testing"

	"github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func TestReadReceiptSave(t *testing.T) {
	d := newDatabase(t)
	for _, tt := range []struct {
		name    string
		target  int64
		want    int64
		changed bool
		err     error
	}{
		{"forward", 3, 3, true, nil},
		{"repeat", 2, 2, false, nil},
		{"backward", 1, 2, false, nil},
		{"missing message", 99, 2, false, repository.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := d.storedConversation(t)
			sender, reader := c.Participants[0].IdentityID, c.Participants[1].IdentityID
			for range 3 {
				d.send(t, c, sender, "text", nil)
			}

			receipt, err := readreceipt.New(c.ID, reader, d.now)
			requireError(t, err, nil)
			receipt.LastReadSequence = 2
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				_, err := d.receipts.Save(ctx, receipt)
				return err
			}), nil)
			receipt.LastReadSequence = tt.target
			var changed bool
			err = d.tx.Do(t.Context(), func(ctx context.Context) error {
				var err error
				changed, err = d.receipts.Save(ctx, receipt)
				return err
			})
			requireError(t, err, tt.err)
			if tt.err == nil && changed != tt.changed {
				t.Fatal("unexpected write result")
			}

			got, err := d.receipts.Get(t.Context(), c.ID, reader)
			requireError(t, err, nil)
			if got.LastReadSequence != tt.want {
				t.Fatalf("watermark=%d", got.LastReadSequence)
			}
		})
	}
}

func TestReadReceiptConcurrentSave(t *testing.T) {
	d := newDatabase(t)
	for _, name := range []string{"maximum watermark wins"} {
		t.Run(name, func(t *testing.T) {
			c := d.storedConversation(t)
			sender, reader := c.Participants[0].IdentityID, c.Participants[1].IdentityID
			for range 5 {
				d.send(t, c, sender, "text", nil)
			}

			var wg sync.WaitGroup
			errs := make(chan error, 5)
			for target := int64(1); target <= 5; target++ {
				wg.Add(1)
				go func(target int64) {
					defer wg.Done()
					errs <- d.tx.Do(t.Context(), func(ctx context.Context) error {
						_, err := d.receipts.Save(
							ctx,
							&readreceipt.ReadReceipt{ConversationID: c.ID, IdentityID: reader, LastReadSequence: target, UpdatedAt: d.now},
						)
						return err
					})
				}(target)
			}

			wg.Wait()
			close(errs)
			for err := range errs {
				requireError(t, err, nil)
			}

			got, err := d.receipts.Get(t.Context(), c.ID, reader)
			requireError(t, err, nil)
			if got.LastReadSequence != 5 {
				t.Fatal("watermark moved backward")
			}
		})
	}
}
