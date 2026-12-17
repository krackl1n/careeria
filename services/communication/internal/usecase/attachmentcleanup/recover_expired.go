package attachmentcleanup

import (
	"context"

	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) RecoverExpired(ctx context.Context) (int, error) {
	count := 0
	err := s.transactions.Do(ctx, func(tx context.Context) error {
		now := s.clock.Now()
		jobs, err := s.jobs.LockExpired(tx, now, s.cfg.BatchSize)
		if err != nil {
			return err
		}

		versions := make([]int64, len(jobs))
		for i, job := range jobs {
			versions[i] = job.Version
			if err := job.RecoverExpired(s.schedule.Next(job.Attempts, now), s.cfg.MaxAttempts, now); err != nil {
				return err
			}
		}

		if err := s.jobs.UpdateMany(tx, jobs, versions); err != nil {
			return err
		}

		count = len(jobs)
		return nil
	})
	if err != nil {
		return 0, apperr.Dependency("recover attachment cleanup leases", err)
	}

	return count, nil
}
