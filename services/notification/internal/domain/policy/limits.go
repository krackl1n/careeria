package policy

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
)

type Delivery struct {
	Lease       time.Duration
	MaxAttempts int
	MaxFanout   int
}

func (p Delivery) Validate() error {
	if p.Lease <= 0 || p.MaxAttempts < 1 || p.MaxFanout < 1 {
		return fmt.Errorf("%w: invalid delivery limits", domain.ErrInvalid)
	}
	return nil
}

func (p Delivery) RequireFanout(recipients, revisions []uuid.UUID) error {
	if len(recipients) == 0 || len(revisions) == 0 || len(recipients) > p.MaxFanout/len(revisions) {
		return domain.ErrLimit
	}
	for _, items := range [][]uuid.UUID{recipients, revisions} {
		seen := make(map[uuid.UUID]bool)
		for _, id := range items {
			if id == uuid.Nil || seen[id] {
				return fmt.Errorf("%w: invalid or repeated fanout target", domain.ErrInvalid)
			}
			seen[id] = true
		}
	}
	return nil
}
