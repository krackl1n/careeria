package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/notification/internal/integrations/stream"
)

func TestInboxSignalsAfterCommit(t *testing.T) {
	for _, rollback := range []bool{false, true} {
		name := "commit"
		if rollback {
			name = "rollback"
		}
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			hubs := []*stream.Hub{f.hub}
			other, err := stream.NewHub(stream.Config{Buffer: 4, MaxConnections: 10})
			if err != nil {
				t.Fatal(err)
			}
			defer other.Close()
			hubs = append(hubs, other)
			for _, hub := range hubs {
				listener, err := stream.NewListener(f.client.Pool(), hub)
				if err != nil {
					t.Fatal(err)
				}
				done := make(chan error, 1)
				go func() { done <- listener.Start(ctx) }()
				t.Cleanup(func() {
					stop, finish := context.WithTimeout(context.Background(), time.Second)
					defer finish()
					_ = listener.Shutdown(stop)
					if err := <-done; err != nil {
						t.Error(err)
					}
				})
			}
			deadline := time.Now().Add(2 * time.Second)
			for {
				var n int
				err := f.client.Executor(ctx).QueryRow(
					ctx,
					"SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND query='LISTEN notification_inbox' AND state='idle'",
				).Scan(&n)
				if err != nil {
					t.Fatal(err)
				}
				if n == 2 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("listeners did not become ready")
				}
				time.Sleep(5 * time.Millisecond)
			}
			first, err := hubs[0].Subscribe(f.recipient)
			if err != nil {
				t.Fatal(err)
			}
			defer first.Close()
			second, err := hubs[1].Subscribe(f.recipient)
			if err != nil {
				t.Fatal(err)
			}
			defer second.Close()
			outsider, err := hubs[1].Subscribe(uuid.New())
			if err != nil {
				t.Fatal(err)
			}
			defer outsider.Close()
			schedule(t, f)
			j := claim(t, f)
			sentinel := errors.New("rollback")
			err = f.tx.Do(ctx, func(tx context.Context) error {
				if err := f.service.Execute(tx, j.ID, j.LeaseToken); err != nil {
					return err
				}
				select {
				case <-first.Events():
					t.Fatal("signal before commit")
				case <-time.After(30 * time.Millisecond):
				}
				if rollback {
					return sentinel
				}
				return nil
			})
			if rollback {
				if !errors.Is(err, sentinel) {
					t.Fatal(err)
				}
				select {
				case <-first.Events():
					t.Fatal("signal after rollback")
				case <-time.After(30 * time.Millisecond):
				}
				if count(t, f, "in_app_notifications") != 0 {
					t.Fatal("inbox committed after rollback")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var firstID uuid.UUID
			select {
			case firstID = <-first.Events():
			case <-time.After(2 * time.Second):
				t.Fatal("first replica missed notification")
			}
			select {
			case id := <-second.Events():
				if id != firstID {
					t.Fatal("replicas received different signals")
				}
			case <-time.After(2 * time.Second):
				t.Fatal("second replica missed notification")
			}
			select {
			case <-outsider.Events():
				t.Fatal("another recipient received signal")
			default:
			}
		})
	}
}
