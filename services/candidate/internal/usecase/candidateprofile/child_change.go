package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func (s *Service) childChange(ctx context.Context, target command.Target, change func(context.Context) error) (int64, error) {
	var version int64
	err := s.deps.Core.Transactions.Do(ctx, func(tx context.Context) error {
		v, err := s.deps.Core.Guard(tx, target)
		if err != nil {
			return err
		}
		if err := change(tx); err != nil {
			return err
		}
		version = v
		return nil
	})
	return version, err
}
