package eventinbox

import (
	"context"

	"github.com/krackl1n/careeria/inbox"
	"github.com/krackl1n/careeria/services/notification/internal/domain/source"
)

type Coordinator struct{ inbox *inbox.Inbox[source.Receipt] }

func New(tx inbox.TxManager, repo inbox.Repository[source.Receipt]) (*Coordinator, error) {
	i, err := inbox.New(tx, repo)
	if err != nil {
		return nil, err
	}
	return &Coordinator{inbox: i}, nil
}

func (c *Coordinator) Apply(ctx context.Context, receipt source.Receipt, handler func(context.Context) error) error {
	return c.inbox.WithInbox(ctx, receipt, inbox.Handler(handler))
}
