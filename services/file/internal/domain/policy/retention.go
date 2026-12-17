package policy

import (
	"fmt"
	"time"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

type Retention struct{ WriteGrace time.Duration }

func (p Retention) Validate() error {
	if p.WriteGrace < 0 {
		return fmt.Errorf("%w: write grace cannot be negative", domain.ErrInvalid)
	}
	return nil
}

func (p Retention) NotBefore(horizon, now time.Time) time.Time {
	deadline := horizon.Add(p.WriteGrace)
	if deadline.Before(now) {
		return now.UTC()
	}
	return deadline.UTC()
}
