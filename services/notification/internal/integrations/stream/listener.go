package stream

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Listener struct {
	pool   *pgxpool.Pool
	hub    *Hub
	cancel context.CancelFunc
	mu     sync.Mutex
}

func NewListener(pool *pgxpool.Pool, hub *Hub) (*Listener, error) {
	if pool == nil || hub == nil {
		return nil, fmt.Errorf("notification listener pool and hub are required")
	}
	return &Listener{pool: pool, hub: hub}, nil
}

func (*Listener) Name() string { return "notification-inbox-listener" }
func (l *Listener) Start(parent context.Context) error {
	ctx, cancel := context.WithCancel(parent)
	l.mu.Lock()
	l.cancel = cancel
	l.mu.Unlock()
	defer cancel()
	connection, err := l.pool.Acquire(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("acquire notification listener: %w", err)
	}
	defer func() { raw := connection.Hijack(); _ = raw.Close(context.Background()) }()
	if _, err := connection.Exec(ctx, "LISTEN notification_inbox"); err != nil {
		return fmt.Errorf("listen to inbox signals: %w", err)
	}
	for {
		message, err := connection.Conn().WaitForNotification(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("wait for inbox signal: %w", err)
		}
		var signal struct {
			Recipient uuid.UUID `json:"recipient_id"`
			ID        uuid.UUID `json:"id"`
		}
		if json.Unmarshal([]byte(message.Payload), &signal) != nil || signal.Recipient == uuid.Nil || signal.ID == uuid.Nil {
			continue
		}
		l.hub.Publish(signal.Recipient, signal.ID)
	}
}

func (l *Listener) Shutdown(ctx context.Context) error {
	l.mu.Lock()
	if l.cancel != nil {
		l.cancel()
	}
	l.mu.Unlock()
	return l.hub.Close()
}
