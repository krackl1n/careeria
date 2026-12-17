package filecleanup

import (
	"context"
	"errors"
	"sync"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
	"github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) ReconcileUploads(ctx context.Context) (int, error) {
	candidates, err := s.sessions.ListReconcile(ctx, s.clock.Now().Add(-s.cfg.ReconcileAfter), s.cfg.BatchSize)
	if err != nil {
		return 0, apperr.Dependency("find unfinished uploads", err)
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
	files, err := s.files.GetMany(ctx, fileIDs)
	if err != nil {
		return 0, apperr.Dependency("read reconciliation files", err)
	}
	byFile := make(map[uuid.UUID]*file.File, len(files))
	for _, f := range files {
		byFile[f.ID] = f
	}
	uploads := make([]string, len(candidates))
	objects := make([]storage.Object, len(candidates))
	outcomes := make([]error, len(candidates))
	var workers sync.WaitGroup
	for i, u := range candidates {
		workers.Go(func() {
			f := byFile[u.FileID]
			if f == nil {
				outcomes[i] = domain.ErrNotFound
				return
			}
			if err := u.RequireUnexpired(s.clock.Now()); err != nil {
				outcomes[i] = err
				return
			}
			if err := f.RequireUploading(); err != nil {
				outcomes[i] = err
				return
			}
			operationCtx, cancel := context.WithTimeout(ctx, s.cfg.OperationTimeout)
			defer cancel()
			multipart := storage.Multipart{ObjectKey: f.StorageObjectKey, UploadID: u.MultipartUploadID, OperationID: u.ID}
			if u.State == uploadsession.Initializing {
				uploads[i], outcomes[i] = s.storage.EnsureMultipart(operationCtx, multipart)
			} else {
				objects[i], outcomes[i] = s.storage.CompleteMultipart(operationCtx, multipart)
				if outcomes[i] == nil {
					outcomes[i] = objects[i].RequirePinned(f.StorageObjectKey)
				}
			}
		})
	}
	workers.Wait()
	count := 0
	var failures []error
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
		bySession := make(map[uuid.UUID]*uploadsession.Session, len(sessions))
		for _, u := range sessions {
			bySession[u.ID] = u
		}
		byBinding := make(map[uuid.UUID]*binding.Binding, len(bindings))
		for _, b := range bindings {
			byBinding[b.ID] = b
		}
		var changedFiles []*file.File
		var fileVersions []int64
		var changedSessions []*uploadsession.Session
		var sessionVersions []int64
		now := s.clock.Now()
		for i, original := range candidates {
			if outcomes[i] != nil {
				failures = append(failures, outcomes[i])
				continue
			}
			u := bySession[original.ID]
			if u == nil {
				return domain.ErrNotFound
			}
			if u.State != original.State || u.Version != original.Version {
				continue
			}
			f, b := byFile[u.FileID], byBinding[u.InitialBindingID]
			if f == nil || b == nil {
				return domain.ErrNotFound
			}
			if err := b.RequireOwner(f.ID, u.CallerService); err != nil {
				return err
			}
			if err := f.RequireUploading(); err != nil {
				failures = append(failures, err)
				continue
			}
			if err := b.RequirePending(); err != nil {
				failures = append(failures, err)
				continue
			}
			before := u.Version
			if u.State == uploadsession.Initializing {
				if err := u.Initialize(uploads[i], now); err != nil {
					failures = append(failures, err)
					continue
				}
			} else {
				if err := u.Complete(now); err != nil {
					failures = append(failures, err)
					continue
				}
				fileVersions = append(fileVersions, f.Version)
				if err := f.BeginChecking(objects[i].VersionID, now); err != nil {
					return err
				}
				changedFiles = append(changedFiles, f)
			}
			sessionVersions = append(sessionVersions, before)
			changedSessions = append(changedSessions, u)
		}
		if err := s.files.UpdateMany(tx, changedFiles, fileVersions); err != nil {
			return err
		}
		if err := s.sessions.UpdateMany(tx, changedSessions, sessionVersions); err != nil {
			return err
		}
		count = len(changedSessions)
		return nil
	})
	if err != nil {
		return 0, apperr.Dependency("persist reconciled uploads", err)
	}
	if len(failures) > 0 {
		return count, apperr.Dependency("unfinished upload reconciliation", errors.Join(failures...))
	}
	return count, nil
}
