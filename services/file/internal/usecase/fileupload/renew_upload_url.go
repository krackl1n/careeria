package fileupload

import (
	"context"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) RenewUploadURL(ctx context.Context, caller access.Caller, id uuid.UUID, partNumber int32, expectedSession, expectedFile int64) (readmodel.Upload, storage.SignedURL, error) {
	if err := caller.RequireTrusted(); err != nil {
		return readmodel.Upload{}, storage.SignedURL{}, apperr.Domain("check upload caller", err)
	}
	if partNumber < 1 {
		return readmodel.Upload{}, storage.SignedURL{}, apperr.Domain("check upload part", domain.ErrInvalid)
	}
	result, err := s.readUpload(ctx, id)
	if err != nil {
		return readmodel.Upload{}, storage.SignedURL{}, err
	}
	if err := result.RequireCaller(caller); err != nil {
		return readmodel.Upload{}, storage.SignedURL{}, apperr.Domain("check upload owner", err)
	}
	if err := s.authorizer.Authorize(ctx, caller, result.Resource(), access.WriteUpload); err != nil {
		return readmodel.Upload{}, storage.SignedURL{}, apperr.Dependency("authorize upload write", err)
	}
	var deadline time.Time
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		f, err := s.files.Lock(tx, result.File.ID)
		if err != nil {
			return err
		}
		session, err := s.sessions.Lock(tx, id)
		if err != nil {
			return err
		}
		if err := session.RequireCaller(caller.Service); err != nil {
			return err
		}
		if err := f.ExpectVersion(expectedFile); err != nil {
			return err
		}
		if err := f.RequireUploading(); err != nil {
			return err
		}
		if err := session.ExpectVersion(expectedSession); err != nil {
			return err
		}
		now := s.clock.Now()
		before := session.Version
		deadline = now.Add(s.cfg.UploadURLTTL)
		if session.ExpiresAt.Before(deadline) {
			deadline = session.ExpiresAt
		}
		if err := session.RecordWriteGrant(deadline, now); err != nil {
			return err
		}
		if err := s.sessions.Update(tx, session, before); err != nil {
			return err
		}
		result.File = f
		result.Session = session
		return nil
	})
	if err != nil {
		return readmodel.Upload{}, storage.SignedURL{}, apperr.Dependency("record upload write grant", err)
	}
	multipart := storage.Multipart{ObjectKey: result.File.StorageObjectKey, UploadID: result.Session.MultipartUploadID, OperationID: result.Session.ID}
	signed, err := s.storage.SignUploadPart(ctx, multipart, partNumber, deadline)
	if err != nil {
		return readmodel.Upload{}, storage.SignedURL{}, apperr.Dependency("sign upload part", err)
	}
	if err := signed.RequireDeadline(deadline, s.clock.Now()); err != nil {
		return readmodel.Upload{}, storage.SignedURL{}, apperr.New(apperr.Internal, "file_upload_grant_invalid", "storage returned an invalid upload grant", err)
	}
	return result, signed, nil
}
