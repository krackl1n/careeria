package runnerdispatch

import (
	"context"

	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) RecoverExpired(ctx context.Context, limit int) (int, error) {
	count := 0
	err := s.transactions.Do(ctx, func(tx context.Context) error {
		now := s.clock.Now().UTC()
		jobs, err := s.jobs.LockExpired(tx, now, limit)
		if err != nil {
			return apperr.Dependency("lock expired runner leases", err)
		}

		versions := make([]int64, len(jobs))
		for i, job := range jobs {
			versions[i] = job.Version
			if err := job.RecoverExpired(s.schedule.Next(job.Attempts, now), s.maxAttempts, now); err != nil {
				return apperr.Domain("recover runner lease", err)
			}
		}

		if err := s.jobs.UpdateMany(tx, jobs, versions); err != nil {
			return apperr.Dependency("save recovered runner leases", err)
		}

		count = len(jobs)
		return nil
	})
	if err != nil {
		return 0, apperr.Dependency("recover runner leases transaction", err)
	}

	return count, nil
}
