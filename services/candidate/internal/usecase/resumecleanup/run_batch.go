package resumecleanup

import (
	"context"
	"errors"
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func (s *Service) RunBatch(ctx context.Context) error {
	jobs, err := s.deps.Jobs.Claim(ctx, s.policy.BatchSize, s.deps.Clock.Now(), s.policy.Lease)
	if err != nil {
		return err
	}

	var failures []error
	for _, job := range jobs {
		if job.LeaseToken == nil {
			failures = append(failures, domain.ErrInvalid)
			continue
		}

		if err := s.release(ctx, job); err != nil {
			next := s.deps.Clock.Now().Add(s.policy.RetryDelay * time.Duration(1<<min(job.Attempts, 10)))
			retryErr := s.deps.Jobs.Retry(ctx, job.ID, *job.LeaseToken, s.deps.Clock.Now(), next, "FILE_UNAVAILABLE")
			failures = append(failures, errors.Join(err, retryErr))
			continue
		}

		if err := s.deps.Jobs.Complete(ctx, job.ID, *job.LeaseToken, s.deps.Clock.Now()); err != nil {
			failures = append(failures, err)
		}
	}

	return errors.Join(failures...)
}
