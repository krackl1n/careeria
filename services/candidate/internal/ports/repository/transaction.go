package repository

import "context"

// TransactionManager scopes aggregate changes, the ACTIVE-profile guard and outbox
// to the same PostgreSQL transaction. Network calls must happen outside Do.
type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}
