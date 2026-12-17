package authorization

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
)

type Config struct {
	Senders           []string
	Recipients        []string
	AllowAnyRecipient bool
}

func (c Config) Validate() error {
	for _, list := range [][]string{c.Senders, c.Recipients} {
		for _, raw := range list {
			id, err := uuid.Parse(raw)
			if err != nil || id == uuid.Nil {
				return fmt.Errorf("notification access policy contains invalid identity")
			}
		}
	}
	return nil
}

type Authorizer struct {
	senders      map[uuid.UUID]bool
	recipients   map[uuid.UUID]bool
	anyRecipient bool
}

func New(c Config) (*Authorizer, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	a := &Authorizer{senders: map[uuid.UUID]bool{}, recipients: map[uuid.UUID]bool{}, anyRecipient: c.AllowAnyRecipient}
	for _, v := range c.Senders {
		a.senders[uuid.MustParse(v)] = true
	}
	for _, v := range c.Recipients {
		a.recipients[uuid.MustParse(v)] = true
	}
	return a, nil
}

func (a *Authorizer) Schedule(ctx context.Context, actor, recipient uuid.UUID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if recipient == uuid.Nil || !a.senders[actor] || (!a.anyRecipient && !a.recipients[recipient]) {
		return fmt.Errorf("schedule recipient: %w", domain.ErrForbidden)
	}
	return nil
}

func (a *Authorizer) Cancel(ctx context.Context, actor, creator, recipient uuid.UUID) error {
	if actor != creator || creator == uuid.Nil {
		return fmt.Errorf("cancel another initiator's notification: %w", domain.ErrForbidden)
	}
	return a.Schedule(ctx, actor, recipient)
}
