package stream

import (
	"fmt"
	"sync"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/readmodel"
)

type Config struct {
	Buffer         int
	MaxConnections int
}

func (c Config) Validate() error {
	if c.Buffer < 1 || c.MaxConnections < 1 {
		return fmt.Errorf("notification stream buffer and connection limit must be positive")
	}
	return nil
}

type Hub struct {
	mu          sync.Mutex
	subscribers map[uuid.UUID]map[*subscription]struct{}
	count       int
	config      Config
	closed      bool
}

type subscription struct {
	hub       *Hub
	recipient uuid.UUID
	events    chan uuid.UUID
	done      chan struct{}
	closed    bool
}

func NewHub(c Config) (*Hub, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &Hub{subscribers: map[uuid.UUID]map[*subscription]struct{}{}, config: c}, nil
}

func (h *Hub) Subscribe(recipient uuid.UUID) (readmodel.Subscription, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil, fmt.Errorf("inbox stream hub closed")
	}
	if recipient == uuid.Nil {
		return nil, domain.ErrInvalid
	}
	if h.count >= h.config.MaxConnections {
		return nil, domain.ErrLimit
	}
	s := &subscription{hub: h, recipient: recipient, events: make(chan uuid.UUID, h.config.Buffer), done: make(chan struct{})}
	if h.subscribers[recipient] == nil {
		h.subscribers[recipient] = map[*subscription]struct{}{}
	}
	h.subscribers[recipient][s] = struct{}{}
	h.count++
	return s, nil
}

func (h *Hub) remove(s *subscription) {
	if s.closed {
		return
	}
	s.closed = true
	delete(h.subscribers[s.recipient], s)
	if len(h.subscribers[s.recipient]) == 0 {
		delete(h.subscribers, s.recipient)
	}
	h.count--
	close(s.done)
}

func (h *Hub) Publish(recipient, id uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.subscribers[recipient] {
		select {
		case s.events <- id:
		default:
			h.remove(s)
		}
	}
}

func (h *Hub) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for _, group := range h.subscribers {
		for s := range group {
			h.remove(s)
		}
	}
	return nil
}

func (s *subscription) Events() <-chan uuid.UUID { return s.events }
func (s *subscription) Done() <-chan struct{}    { return s.done }
func (s *subscription) Close()                   { s.hub.mu.Lock(); defer s.hub.mu.Unlock(); s.hub.remove(s) }
