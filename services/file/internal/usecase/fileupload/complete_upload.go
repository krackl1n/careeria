package fileupload

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
	"github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) CompleteUpload(ctx context.Context, caller access.Caller, id uuid.UUID, expectedSession, expectedFile int64) (readmodel.Upload, error) {
	if err := caller.RequireTrusted(); err != nil {
		return readmodel.Upload{}, apperr.Domain("check upload caller", err)
	}
	result, err := s.readUpload(ctx, id)
	if err != nil {
		return readmodel.Upload{}, err
	}
	if err := result.RequireCaller(caller); err != nil {
		return readmodel.Upload{}, apperr.Domain("check completion owner", err)
	}
	if err := s.authorizer.Authorize(ctx, caller, result.Resource(), access.CompleteUpload); err != nil {
		return readmodel.Upload{}, apperr.Dependency("authorize upload completion", err)
	}
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		f, err := s.files.Lock(tx, result.File.ID)
		if err != nil {
			return err
		}
		session, err := s.sessions.Lock(tx, id)
		if err != nil {
			return err
		}
		b, err := s.bindings.Lock(tx, session.InitialBindingID)
		if err != nil {
			return err
		}
		current := readmodel.Upload{File: f, Session: session, Binding: b}
		if err := current.RequireCaller(caller); err != nil {
			return err
		}
		if session.State == uploadsession.Completed {
			result = current
			return nil
		}
		if err := f.RequireUploading(); err != nil {
			return err
		}
		if err := b.RequirePending(); err != nil {
			return err
		}
		now := s.clock.Now()
		if err := session.RequireUnexpired(now); err != nil {
			return err
		}
		if session.State != uploadsession.Completing {
			if err := session.ExpectVersion(expectedSession); err != nil {
				return err
			}
			beforeFile, beforeSession := f.Version, session.Version
			if err := f.GuardBindingChange(expectedFile, now); err != nil {
				return err
			}
			if err := session.StartCompletion(now); err != nil {
				return err
			}
			if err := s.files.Update(tx, f, beforeFile); err != nil {
				return err
			}
			if err := s.sessions.Update(tx, session, beforeSession); err != nil {
				return err
			}
		}
		result = current
		return nil
	})
	if err != nil {
		return readmodel.Upload{}, apperr.Dependency("start upload completion", err)
	}
	if result.Session.State == uploadsession.Completed {
		return result, nil
	}
	object, err := s.storage.CompleteMultipart(
		ctx,
		storage.Multipart{ObjectKey: result.File.StorageObjectKey, UploadID: result.Session.MultipartUploadID, OperationID: result.Session.ID},
	)
	if err != nil {
		return readmodel.Upload{}, apperr.Dependency("complete multipart upload", err)
	}
	if err := object.RequirePinned(result.File.StorageObjectKey); err != nil {
		return readmodel.Upload{}, apperr.Domain("verify completed object address", err)
	}
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		f, err := s.files.Lock(tx, result.File.ID)
		if err != nil {
			return err
		}
		session, err := s.sessions.Lock(tx, id)
		if err != nil {
			return err
		}
		b, err := s.bindings.Lock(tx, session.InitialBindingID)
		if err != nil {
			return err
		}
		current := readmodel.Upload{File: f, Session: session, Binding: b}
		if err := current.RequireCaller(caller); err != nil {
			return err
		}
		if session.State == uploadsession.Completed {
			if f.StorageVersionID != object.VersionID {
				return domain.ErrObjectVersion
			}
			result = current
			return nil
		}
		if err := b.RequirePending(); err != nil {
			return err
		}
		now := s.clock.Now()
		beforeFile, beforeSession := f.Version, session.Version
		if err := session.Complete(now); err != nil {
			return err
		}
		if err := f.BeginChecking(object.VersionID, now); err != nil {
			return err
		}
		if err := s.files.Update(tx, f, beforeFile); err != nil {
			return err
		}
		if err := s.sessions.Update(tx, session, beforeSession); err != nil {
			return err
		}
		result = current
		return nil
	})
	if err != nil {
		return readmodel.Upload{}, apperr.Dependency("pin completed upload version", err)
	}
	return result, nil
}
