package submission

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
)

type Observation struct {
	OperationID uuid.UUID
	Status      Status
	Metrics     Metrics
}

func (o Observation) ApplyTo(s *Submission, now time.Time) error {
	if s == nil {
		return fmt.Errorf("runner observation: %w", domain.ErrInvalid)
	}
	if o.Status.Terminal() {
		return s.Complete(o.OperationID, o.Status, o.Metrics, now)
	}
	if o.Status == Running {
		return s.MarkRunning(o.OperationID, now)
	}
	if o.Status != Pending {
		return fmt.Errorf("runner observation status: %w", domain.ErrInvalid)
	}
	if err := s.checkTime(now); err != nil {
		return err
	}
	if o.OperationID == uuid.Nil || o.OperationID != s.RunnerOperationID {
		return fmt.Errorf("runner observation operation: %w", domain.ErrOperationMismatch)
	}
	return nil
}
