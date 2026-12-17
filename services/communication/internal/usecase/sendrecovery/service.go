package sendrecovery

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
	"time"
)

type Operations interface {
	LockRecoverable(context.Context, time.Time, int) ([]*sendoperation.Operation, error)
	UpdateRecoveryMany(context.Context, []*sendoperation.Operation, []int64) error
}
type Transactions interface {
	Do(context.Context, func(context.Context) error) error
}
type Clock interface{ Now() time.Time }
type Config struct {
	BatchSize  int
	RetryDelay time.Duration
}

func (c Config) Validate() error {
	if c.BatchSize < 1 || c.BatchSize > 1000 || c.RetryDelay <= 0 {
		return fmt.Errorf("positive send recovery batch size and retry delay are required")
	}
	return nil
}

type Service struct {
	operations   Operations
	transactions Transactions
	clock        Clock
	cfg          Config
}

func NewService(operations Operations, transactions Transactions, clock Clock, cfg Config) (*Service, error) {
	if operations == nil || transactions == nil || clock == nil {
		return nil, fmt.Errorf("send recovery operations, transactions and clock are required")
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Service{operations: operations, transactions: transactions, clock: clock, cfg: cfg}, nil
}
func (s *Service) Claim(ctx context.Context) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := s.transactions.Do(ctx, func(tx context.Context) error {
		now := s.clock.Now()
		ops, err := s.operations.LockRecoverable(tx, now.Add(-s.cfg.RetryDelay), s.cfg.BatchSize)
		if err != nil {
			return err
		}
		versions := make([]int64, len(ops))
		ids = make([]uuid.UUID, len(ops))
		for i, op := range ops {
			versions[i] = op.Version
			ids[i] = op.ID
			if err := op.ClaimRecovery(now); err != nil {
				return err
			}
		}
		return s.operations.UpdateRecoveryMany(tx, ops, versions)
	})
	if err != nil {
		return nil, apperr.Dependency("claim pending send recovery", err)
	}
	return ids, nil
}
