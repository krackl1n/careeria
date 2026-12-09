package candidatequery

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
)

func read[T any](ctx context.Context, transactions TransactionManager, load func(context.Context) (T, error)) (T, error) {
	var result T
	err := transactions.Do(ctx, func(ctx context.Context) error {
		var err error
		result, err = load(ctx)
		return err
	})
	return result, apperr.Wrap("candidatequery.read", err)
}
