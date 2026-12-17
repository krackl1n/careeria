package readmodel

import "github.com/google/uuid"

type Subscription interface {
	Events() <-chan uuid.UUID
	Done() <-chan struct{}
	Close()
}
