package notification

import (
	"context"

	"github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/usecase/apperr"
)

func (s *Service) FetchPending(ctx context.Context, limit int) ([]*job.Job, error) {
	var result []*job.Job
	err := s.transactions.Do(ctx, func(tx context.Context) error {
		now := s.clock.Now()
		var err error
		result, err = s.jobs.LockDue(tx, now, limit)
		if err != nil {
			return err
		}
		for _, entity := range result {
			if err := entity.Claim(s.ids.New(), now, s.limits.Lease); err != nil {
				return err
			}
		}
		return s.jobs.UpdateMany(tx, result)
	})
	if err != nil {
		return nil, apperr.Wrap("claim pending notifications", err)
	}
	return result, nil
}
