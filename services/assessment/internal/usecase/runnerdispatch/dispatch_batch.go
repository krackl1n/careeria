package runnerdispatch

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) DispatchBatch(ctx context.Context, limit int) (int, error) {
	var claimed []*runnerjob.Job
	err := s.transactions.Do(ctx, func(tx context.Context) error {
		now := s.clock.Now().UTC()
		jobs, err := s.jobs.LockDue(tx, now, limit)
		if err != nil {
			return apperr.Dependency("lock runner jobs", err)
		}

		versions := make([]int64, len(jobs))
		for i, job := range jobs {
			versions[i] = job.Version
			if err := job.Claim(s.ids.New(), s.lease, now); err != nil {
				return apperr.Domain("claim runner job", err)
			}
		}

		if err := s.jobs.UpdateMany(tx, jobs, versions); err != nil {
			return apperr.Dependency("save runner claims", err)
		}

		claimed = jobs
		return nil
	})
	if err != nil {
		return 0, apperr.Dependency("claim runner jobs transaction", err)
	}

	if len(claimed) == 0 {
		return 0, nil
	}

	submissionIDs := make([]uuid.UUID, len(claimed))
	leases := make(map[uuid.UUID]*runnerjob.Job, len(claimed))
	for i, job := range claimed {
		submissionIDs[i] = job.SubmissionID
		leases[job.SubmissionID] = job
	}

	executions, err := s.submissions.GetExecutions(ctx, submissionIDs)
	if err != nil {
		return 0, apperr.Dependency("load runner executions", err)
	}

	if len(executions) != len(claimed) {
		return 0, apperr.Domain("missing claimed runner execution", domain.ErrNotFound)
	}

	outcomes := make(map[uuid.UUID]submission.Observation, len(executions))
	failures := make(map[uuid.UUID]string)
	for _, execution := range executions {
		if err := ctx.Err(); err != nil {
			return 0, apperr.Dependency("dispatch runner canceled", err)
		}

		attempt := execution.Submission
		lease := leases[attempt.ID]
		if lease == nil || lease.RunnerOperationID != attempt.RunnerOperationID {
			return 0, apperr.Domain("runner execution does not match claim", domain.ErrOperationMismatch)
		}

		if err := lease.RequireLease(lease.LeaseToken, s.clock.Now().UTC()); err != nil {
			if errors.Is(err, domain.ErrLeaseLost) {
				continue
			}

			return 0, apperr.Domain("check runner lease before dispatch", err)
		}

		observed, err := s.runner.Submit(ctx, attempt, execution.TestSuiteFileID)
		if err != nil {
			failures[attempt.ID] = "RUNNER_UNAVAILABLE"
			continue
		}

		preview := *attempt
		if err := observed.ApplyTo(&preview, s.clock.Now().UTC()); err != nil {
			failures[attempt.ID] = "RUNNER_PROTOCOL_ERROR"
			continue
		}

		outcomes[attempt.ID] = observed
	}

	count := 0
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		jobs, err := s.jobs.LockMany(tx, submissionIDs)
		if err != nil {
			return apperr.Dependency("lock dispatched runner jobs", err)
		}

		attempts, err := s.submissions.LockMany(tx, submissionIDs)
		if err != nil {
			return apperr.Dependency("lock dispatched attempts", err)
		}

		byID := make(map[uuid.UUID]*submission.Submission, len(attempts))
		for _, attempt := range attempts {
			byID[attempt.ID] = attempt
		}

		var changedJobs []*runnerjob.Job
		var changedAttempts []*submission.Submission
		var jobVersions, attemptVersions []int64
		var completions completionBatch
		now := s.clock.Now().UTC()
		for _, job := range jobs {
			lease, ok := leases[job.SubmissionID]
			if !ok {
				continue
			}

			token := lease.LeaseToken
			if err := job.RequireLease(token, now); err != nil {
				if errors.Is(err, domain.ErrLeaseLost) {
					continue
				}

				return apperr.Domain("runner lease", err)
			}

			beforeJob := job.Version
			if code, failed := failures[job.SubmissionID]; failed {
				if err := job.RetryAt(token, s.schedule.Next(job.Attempts, now), s.maxAttempts, code, now); err != nil {
					return apperr.Domain("schedule runner retry", err)
				}
			} else {
				observed, ok := outcomes[job.SubmissionID]
				attempt := byID[job.SubmissionID]
				if !ok || attempt == nil {
					return apperr.Domain("missing runner outcome", domain.ErrNotFound)
				}

				before := attempt.Version
				if err := observed.ApplyTo(attempt, now); err != nil {
					return apperr.Domain("apply runner dispatch observation", err)
				}

				if err := job.MarkDispatched(token, now); err != nil {
					return apperr.Domain("acknowledge runner dispatch", err)
				}

				if attempt.Version != before {
					changedAttempts = append(changedAttempts, attempt)
					attemptVersions = append(attemptVersions, before)
					if attempt.Status.Terminal() {
						completions = append(completions, event.TaskSubmissionCompleted{
							SessionID:    attempt.SessionID,
							SubmissionID: attempt.ID,
							Version:      attempt.Version,
						})
					}
				}
			}

			changedJobs = append(changedJobs, job)
			jobVersions = append(jobVersions, beforeJob)
		}

		if err := s.jobs.UpdateMany(tx, changedJobs, jobVersions); err != nil {
			return apperr.Dependency("save dispatched jobs", err)
		}

		if err := s.submissions.UpdateMany(tx, changedAttempts, attemptVersions); err != nil {
			return apperr.Dependency("save dispatched attempts", err)
		}

		if err := completions.Save(tx, s.outbox, s.encoder, s.ids, now); err != nil {
			return err
		}

		count = len(changedJobs)
		return nil
	})
	if err != nil {
		return 0, apperr.Dependency("save runner dispatch transaction", err)
	}

	return count, nil
}
