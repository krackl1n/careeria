package candidateprofile

import (
	"context"

	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func (s *Service) childChange(ctx context.Context, target dto.Target, change func(context.Context) error) (int64, error) {
	var version int64
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		v, err := s.guardProfile(txCtx, target)
		if err != nil {
			return err
		}

		if err := change(txCtx); err != nil {
			return err
		}

		version = v
		return nil
	})
	return version, err
}
