package attachmentcleanup

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/krackl1n/careeria/services/communication/internal/domain/attachmentcleanup"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) RunBatch(ctx context.Context) (int, error) {
	var jobs []*attachmentcleanup.Job
	err := s.transactions.Do(ctx, func(tx context.Context) error {
		now := s.clock.Now()
		var err error
		jobs, err = s.jobs.LockDue(tx, now, s.cfg.BatchSize)
		if err != nil {
			return err
		}

		versions := make([]int64, len(jobs))
		for i, job := range jobs {
			versions[i] = job.Version
			if err := job.Claim(s.ids.New(), s.cfg.Lease, now); err != nil {
				return err
			}
		}

		return s.jobs.UpdateMany(tx, jobs, versions)
	})
	if err != nil {
		return 0, apperr.Dependency("claim attachment cleanup batch", err)
	}

	if len(jobs) == 0 {
		return 0, nil
	}

	outcomes := make([]error, len(jobs))
	var workers sync.WaitGroup
	for i, job := range jobs {
		workers.Go(func() {
			if err := job.RequireLease(job.LeaseToken, s.clock.Now()); err != nil {
				outcomes[i] = err
				return
			}

			operation, cancel := context.WithTimeout(ctx, s.cfg.OperationTimeout)
			defer cancel()
			outcomes[i] = s.files.Release(operation, job.FileID, job.BindingID, job.ReleaseOperationID)
		})
	}

	workers.Wait()
	completed := make([]*attachmentcleanup.Job, 0, len(jobs))
	versions := make([]int64, 0, len(jobs))
	var failures []error
	success := 0
	for i, job := range jobs {
		now := s.clock.Now()
		token := job.LeaseToken
		before := job.Version
		if err := job.RequireLease(token, now); err != nil {
			failures = append(failures, err)
			continue
		}

		if outcomes[i] != nil {
			if err := job.RetryAfter(token, "FILE_RELEASE_UNAVAILABLE", s.schedule.Next(job.Attempts, now), s.cfg.MaxAttempts, now); err != nil {
				return 0, apperr.Domain("schedule attachment cleanup", err)
			}

			failures = append(failures, fmt.Errorf("release file %s: %w", job.FileID, outcomes[i]))
		} else {
			if err := job.Succeed(token, now); err != nil {
				return 0, apperr.Domain("complete attachment cleanup", err)
			}

			success++
		}

		completed = append(completed, job)
		versions = append(versions, before)
	}

	err = s.transactions.Do(ctx, func(tx context.Context) error {
		return s.jobs.UpdateMany(tx, completed, versions)
	})
	if err != nil {
		return 0, apperr.Dependency("persist attachment cleanup results", err)
	}

	if len(failures) > 0 {
		return success, apperr.Dependency("attachment cleanup has unfinished jobs", errors.Join(failures...))
	}

	return success, nil
}
