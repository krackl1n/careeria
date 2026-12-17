package runnerdispatch

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) ReconcileBatch(
	ctx context.Context,
	limit int,
	cursor *readmodel.TimeCursor,
) (int, *readmodel.TimeCursor, error) {
	page, err := s.submissions.ListRunning(ctx, limit, cursor)
	if err != nil {
		return 0, nil, apperr.Dependency("list running submissions", err)
	}

	outcomes := make(map[uuid.UUID]submission.Observation, len(page.Submissions))
	var failures []error
	var targetIDs []uuid.UUID
	for _, attempt := range page.Submissions {
		if err := ctx.Err(); err != nil {
			return 0, nil, apperr.Dependency("reconcile runner canceled", err)
		}

		observed, err := s.runner.Poll(ctx, attempt.RunnerOperationID)
		if err != nil {
			failures = append(failures, apperr.Dependency("poll runner", err))
			continue
		}

		preview := *attempt
		if err := observed.ApplyTo(&preview, s.clock.Now().UTC()); err != nil {
			failures = append(failures, apperr.New(
				apperr.Unavailable,
				"assessment_runner_protocol_error",
				"runner returned an invalid observation",
				err,
			))
			continue
		}

		if preview.Version == attempt.Version {
			continue
		}

		outcomes[attempt.ID] = observed
		targetIDs = append(targetIDs, attempt.ID)
	}

	if len(targetIDs) == 0 {
		return 0, page.Next, errors.Join(failures...)
	}

	count := 0
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		attempts, err := s.submissions.LockMany(tx, targetIDs)
		if err != nil {
			return apperr.Dependency("lock reconciled submissions", err)
		}

		var changed []*submission.Submission
		var versions []int64
		var completions completionBatch
		now := s.clock.Now().UTC()
		for _, attempt := range attempts {
			observed := outcomes[attempt.ID]
			before := attempt.Version
			if err := observed.ApplyTo(attempt, now); err != nil {
				return apperr.Domain("apply reconciled runner observation", err)
			}

			if attempt.Version == before {
				continue
			}

			changed = append(changed, attempt)
			versions = append(versions, before)
			if attempt.Status.Terminal() {
				completions = append(completions, event.TaskSubmissionCompleted{
					SessionID:    attempt.SessionID,
					SubmissionID: attempt.ID,
					Version:      attempt.Version,
				})
			}
		}

		if err := s.submissions.UpdateMany(tx, changed, versions); err != nil {
			return apperr.Dependency("save reconciled submissions", err)
		}

		if err := completions.Save(tx, s.outbox, s.encoder, s.ids, now); err != nil {
			return err
		}

		count = len(changed)
		return nil
	})
	if err != nil {
		return 0, page.Next, apperr.Dependency("reconcile runner transaction", err)
	}

	return count, page.Next, errors.Join(failures...)
}
