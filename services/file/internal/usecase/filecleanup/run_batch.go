package filecleanup

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) RunBatch(ctx context.Context) (int, error) {
	var jobs []*cleanup.Job
	err := s.transactions.Do(ctx, func(tx context.Context) error {
		now := s.clock.Now()
		var err error
		jobs, err = s.jobs.LockDue(tx, now, s.cfg.BatchSize)
		if err != nil {
			return err
		}
		for _, j := range jobs {
			if err := j.Claim(s.ids.New(), s.cfg.Lease, now); err != nil {
				return err
			}
		}
		return s.jobs.SaveClaims(tx, jobs)
	})
	if err != nil {
		return 0, apperr.Dependency("claim cleanup batch", err)
	}
	if len(jobs) == 0 {
		return 0, nil
	}
	fileIDs := make([]uuid.UUID, len(jobs))
	for i, j := range jobs {
		fileIDs[i] = j.FileID
	}
	files, err := s.files.GetMany(ctx, fileIDs)
	if err != nil {
		return 0, apperr.Dependency("read cleanup files", err)
	}
	byFile := make(map[uuid.UUID]*file.File, len(files))
	for _, f := range files {
		byFile[f.ID] = f
	}
	counts, err := s.bindings.CountHoldingMany(ctx, fileIDs)
	if err != nil {
		return 0, apperr.Dependency("read cleanup retention", err)
	}
	horizons, err := s.sessions.WriteHorizons(ctx, fileIDs)
	if err != nil {
		return 0, apperr.Dependency("read cleanup write horizons", err)
	}
	outcomes := make([]error, len(jobs))
	var workers sync.WaitGroup
	for i, j := range jobs {
		workers.Go(func() {
			f := byFile[j.FileID]
			if f == nil {
				outcomes[i] = domain.ErrNotFound
				return
			}
			if err := j.RequireLease(j.LeaseToken, s.clock.Now()); err != nil {
				outcomes[i] = err
				return
			}
			if f.State == file.Deleted {
				return
			}
			if err := f.RequireCleanup(counts[f.ID], horizons[f.ID], s.retention.WriteGrace, s.clock.Now()); err != nil {
				outcomes[i] = err
				return
			}
			operationCtx, cancel := context.WithTimeout(ctx, s.cfg.OperationTimeout)
			defer cancel()
			empty, err := s.storage.Purge(operationCtx, f.StorageObjectKey)
			if err != nil {
				outcomes[i] = err
				return
			}
			if !empty {
				outcomes[i] = fmt.Errorf("%w: storage still contains versions or multipart uploads", domain.ErrRetained)
			}
		})
	}
	workers.Wait()
	var finished []*cleanup.Job
	var expectedJobs []int64
	var tokens []uuid.UUID
	var deleted []*file.File
	var expectedFiles []int64
	var failures []error
	success := 0
	for i, j := range jobs {
		now := s.clock.Now()
		token := j.LeaseToken
		before := j.Version
		if err := j.RequireLease(token, now); err != nil {
			failures = append(failures, err)
			continue
		}
		if outcomes[i] != nil {
			if err := j.RetryAfter(token, "STORAGE_UNAVAILABLE", now.Add(s.backoff.Delay(j.Attempts)), s.cfg.MaxAttempts, now); err != nil {
				return 0, apperr.Domain("schedule cleanup retry", err)
			}
			failures = append(failures, outcomes[i])
		} else {
			f := byFile[j.FileID]
			if f.State != file.Deleted {
				beforeFile := f.Version
				if err := f.MarkDeleted(now); err != nil {
					return 0, apperr.Domain("finish file deletion", err)
				}
				deleted = append(deleted, f)
				expectedFiles = append(expectedFiles, beforeFile)
			}
			if err := j.Succeed(token, now); err != nil {
				return 0, apperr.Domain("finish cleanup job", err)
			}
			success++
		}
		finished = append(finished, j)
		expectedJobs = append(expectedJobs, before)
		tokens = append(tokens, token)
	}
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		if err := s.jobs.SaveResults(tx, finished, expectedJobs, tokens); err != nil {
			return err
		}
		return s.files.UpdateMany(tx, deleted, expectedFiles)
	})
	if err != nil {
		return 0, apperr.Dependency("persist fenced cleanup results", err)
	}
	if len(failures) > 0 {
		return success, apperr.Dependency("cleanup batch has unfinished jobs", errors.Join(failures...))
	}
	return success, nil
}
