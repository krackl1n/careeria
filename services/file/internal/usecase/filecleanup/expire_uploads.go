package filecleanup

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) ExpireUploads(ctx context.Context) (int, error) {
	candidates, err := s.sessions.ListExpired(ctx, s.clock.Now(), s.cfg.BatchSize)
	if err != nil {
		return 0, apperr.Dependency("find expired uploads", err)
	}
	if len(candidates) == 0 {
		return 0, nil
	}
	fileIDs := make([]uuid.UUID, len(candidates))
	sessionIDs := make([]uuid.UUID, len(candidates))
	bindingIDs := make([]uuid.UUID, len(candidates))
	for i, u := range candidates {
		fileIDs[i] = u.FileID
		sessionIDs[i] = u.ID
		bindingIDs[i] = u.InitialBindingID
	}
	count := 0
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		files, err := s.files.LockMany(tx, fileIDs)
		if err != nil {
			return err
		}
		sessions, err := s.sessions.LockMany(tx, sessionIDs)
		if err != nil {
			return err
		}
		bindings, err := s.bindings.LockMany(tx, bindingIDs)
		if err != nil {
			return err
		}
		byFile := make(map[uuid.UUID]*file.File, len(files))
		for _, f := range files {
			byFile[f.ID] = f
		}
		byBinding := make(map[uuid.UUID]*binding.Binding, len(bindings))
		for _, b := range bindings {
			byBinding[b.ID] = b
		}
		var changedSessions []*uploadsession.Session
		var sessionVersions []int64
		var changedBindings []*binding.Binding
		var bindingVersions []int64
		var changedFiles []*file.File
		var fileVersions []int64
		now := s.clock.Now()
		for _, u := range sessions {
			if !u.DueToExpire(now) {
				continue
			}
			f, b := byFile[u.FileID], byBinding[u.InitialBindingID]
			if f == nil || b == nil {
				return domain.ErrNotFound
			}
			if err := b.RequireOwner(f.ID, u.CallerService); err != nil {
				return err
			}
			sessionVersions = append(sessionVersions, u.Version)
			if err := u.Expire(now); err != nil {
				return err
			}
			changedSessions = append(changedSessions, u)
			if b.Status != binding.Released {
				bindingVersions = append(bindingVersions, b.Version)
				if _, err := b.Release(u.CallerService, s.ids.New(), now); err != nil {
					return err
				}
				changedBindings = append(changedBindings, b)
			}
			if f.State != file.Deleting && f.State != file.Deleted {
				fileVersions = append(fileVersions, f.Version)
				if err := f.GuardBindingChange(f.Version, now); err != nil {
					return err
				}
				changedFiles = append(changedFiles, f)
			}
		}
		if err := s.sessions.UpdateMany(tx, changedSessions, sessionVersions); err != nil {
			return err
		}
		if err := s.bindings.UpdateMany(tx, changedBindings, bindingVersions); err != nil {
			return err
		}
		counts, err := s.bindings.CountHoldingMany(tx, fileIDs)
		if err != nil {
			return err
		}
		protected, err := s.sessions.HasOpenMany(tx, fileIDs)
		if err != nil {
			return err
		}
		horizons, err := s.sessions.WriteHorizons(tx, fileIDs)
		if err != nil {
			return err
		}
		var jobs []*cleanup.Job
		for _, f := range changedFiles {
			if counts[f.ID] != 0 || protected[f.ID] {
				continue
			}
			if err := f.BeginDeleting(counts[f.ID], protected[f.ID], now); err != nil {
				return err
			}
			deadline := s.retention.NotBefore(horizons[f.ID], now)
			j, err := cleanup.New(s.ids.New(), f.ID, s.ids.New(), "UPLOAD_EXPIRED", deadline, now)
			if err != nil {
				return err
			}
			jobs = append(jobs, j)
		}
		if err := s.files.UpdateMany(tx, changedFiles, fileVersions); err != nil {
			return err
		}
		if err := s.jobs.CreateMany(tx, jobs); err != nil {
			return err
		}
		count = len(changedSessions)
		return nil
	})
	if err != nil {
		return 0, apperr.Dependency("expire upload batch", err)
	}
	return count, nil
}
