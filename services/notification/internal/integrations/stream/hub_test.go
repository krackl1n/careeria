package stream

import (
	"testing"

	"github.com/google/uuid"
)

func TestHubPublish(t *testing.T) {
	for _, tt := range []struct {
		name           string
		otherRecipient bool
		overflow       bool
	}{{name: "own"}, {name: "foreign", otherRecipient: true}, {name: "slow client", overflow: true}} {
		t.Run(tt.name, func(t *testing.T) {
			hub, err := NewHub(Config{Buffer: 1, MaxConnections: 2})
			if err != nil {
				t.Fatal(err)
			}
			defer hub.Close()
			recipient := uuid.New()
			sub, err := hub.Subscribe(recipient)
			if err != nil {
				t.Fatal(err)
			}
			defer sub.Close()
			target := recipient
			if tt.otherRecipient {
				target = uuid.New()
			}
			id := uuid.New()
			hub.Publish(target, id)
			if tt.overflow {
				hub.Publish(target, uuid.New())
				select {
				case <-sub.Done():
				default:
					t.Fatal("overflowed client remained subscribed")
				}
				return
			}
			select {
			case got := <-sub.Events():
				if tt.otherRecipient || got != id {
					t.Fatal("wrong signal")
				}
			default:
				if !tt.otherRecipient {
					t.Fatal("signal missing")
				}
			}
		})
	}
}
