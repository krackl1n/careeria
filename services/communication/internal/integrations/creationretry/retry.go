package creationretry

import (
	"context"
	"errors"
	"fmt"

	"github.com/krackl1n/careeria/retry"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
)

type Retry struct{ MaxAttempts int }

func (r Retry) Do(ctx context.Context, operation func(context.Context) error) error {
	if r.MaxAttempts < 1 {
		return fmt.Errorf("positive creation retry attempts are required")
	}

	return retry.DoError(ctx, retry.Config[struct{}]{
		MaxAttempts: r.MaxAttempts,
		RetryIf: func(_ struct{}, err error) bool {
			return errors.Is(err, domain.ErrAlreadyExists)
		},
	}, operation)
}
