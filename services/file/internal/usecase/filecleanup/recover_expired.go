package filecleanup

import (
	"context"

	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) RecoverExpired(ctx context.Context) (int, error) {
	count := 0
	err := s.transactions.Do(ctx, func(tx context.Context) error {
		now := s.clock.Now()
		jobs, err := s.jobs.LockExpired(tx, now, s.cfg.BatchSize)
		if err != nil {
			return err
		}
		for _, j := range jobs {
			next := now.Add(s.backoff.Delay(j.Attempts))
			if err := j.RecoverExpired(next, s.cfg.MaxAttempts, now); err != nil {
				return err
			}
		}
		if err := s.jobs.SaveExpired(tx, jobs); err != nil {
			return err
		}
		count = len(jobs)
		return nil
	})
	if err != nil {
		return 0, apperr.Dependency("recover expired cleanup leases", err)
	}
	return count, nil
}
