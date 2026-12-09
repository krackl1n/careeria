package resumecleanup

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
)

func (s *Service) RunBatch(ctx context.Context) error {
	var jobs []*cleanup.Job
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		now := s.deps.Clock.Now().UTC().Truncate(time.Microsecond)
		var err error
		jobs, err = s.deps.Jobs.LockPending(txCtx, s.options.BatchSize, now)
		if err != nil {
			return err
		}
		expected := make([]int64, len(jobs))
		for i, job := range jobs {
			expected[i] = job.Version
			if err := job.Claim(s.deps.IDs.New(), now, s.options.Lease); err != nil {
				return err
			}
		}
		return s.deps.Jobs.UpdateBatch(txCtx, jobs, expected)
	})
	if err != nil {
		return fmt.Errorf("claim cleanup batch: %w", err)
	}
	if len(jobs) == 0 {
		return nil
	}
	versionIDs := make([]uuid.UUID, len(jobs))
	jobIDs := make([]uuid.UUID, len(jobs))
	tokens := make(map[uuid.UUID]uuid.UUID, len(jobs))
	for i, job := range jobs {
		versionIDs[i] = job.ResumeVersionID
		jobIDs[i] = job.ID
		tokens[job.ID] = *job.LeaseToken
	}
	bindings, err := s.deps.Bindings.GetMany(ctx, versionIDs)
	if err != nil {
		return fmt.Errorf("read cleanup bindings: %w", err)
	}
	byVersion := make(map[uuid.UUID]cleanup.Binding, len(bindings))
	for _, binding := range bindings {
		byVersion[binding.ResumeVersionID] = binding
	}
	failures := make(map[uuid.UUID]error, len(jobs))
	for _, job := range jobs {
		binding, found := byVersion[job.ResumeVersionID]
		if !found {
			failures[job.ID] = domain.ErrNotFound
			continue
		}
		observation, err := s.deps.Files.Lookup(ctx, job.UploadOperationID)
		if err != nil {
			failures[job.ID] = fmt.Errorf("look up cleanup file: %w", err)
			continue
		}
		release, err := job.ReleaseFile(binding, observation)
		if err != nil {
			failures[job.ID] = err
			continue
		}
		if release {
			failures[job.ID] = s.deps.Files.Release(ctx, job.OperationID, job.UploadOperationID, binding.CandidateID, job.ResumeVersionID, observation.FileID)
		}
	}
	var completionErrors []error
	err = s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		current, err := s.deps.Jobs.GetMany(txCtx, jobIDs)
		if err != nil {
			return err
		}
		if len(current) != len(jobIDs) {
			return fmt.Errorf("complete cleanup batch: %w: claimed jobs are missing", domain.ErrNotFound)
		}
		updates := make([]*cleanup.Job, 0, len(current))
		expected := make([]int64, 0, len(current))
		now := s.deps.Clock.Now().UTC().Truncate(time.Microsecond)
		for _, job := range current {
			before := job.Version
			if failures[job.ID] != nil {
				err = job.Retry(tokens[job.ID], now, s.deps.Retry.Next(job.Attempts, now), "FILE_UNAVAILABLE")
			} else {
				err = job.Complete(tokens[job.ID], now)
			}
			if err != nil {
				completionErrors = append(completionErrors, err)
				continue
			}
			updates = append(updates, job)
			expected = append(expected, before)
		}
		return s.deps.Jobs.UpdateBatch(txCtx, updates, expected)
	})
	for _, failure := range failures {
		if failure != nil {
			completionErrors = append(completionErrors, failure)
		}
	}
	return errors.Join(append(completionErrors, err)...)
}
