package filebinding

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) GetDownloadURL(ctx context.Context, caller access.Caller, fileID, bindingID uuid.UUID) (storage.SignedURL, error) {
	if err := caller.RequireTrusted(); err != nil {
		return storage.SignedURL{}, apperr.Domain("check download caller", err)
	}
	f, err := s.files.GetByID(ctx, fileID)
	if err != nil {
		return storage.SignedURL{}, apperr.Dependency("read download file", err)
	}
	b, err := s.bindings.GetByID(ctx, bindingID)
	if err != nil {
		return storage.SignedURL{}, apperr.Dependency("read download binding", err)
	}
	if err := b.RequireOwner(fileID, caller.Service); err != nil {
		return storage.SignedURL{}, apperr.Domain("check download scope", err)
	}
	resource := access.Resource{
		FileID:          f.ID,
		BindingID:       b.ID,
		OwnerIdentityID: f.OwnerIdentityID,
		Purpose:         f.Purpose,
		OwnerService:    b.OwnerService,
		ResourceType:    b.ResourceType,
		ResourceID:      b.ResourceID,
	}
	if err := s.authorizer.Authorize(ctx, caller, resource, access.DownloadFile); err != nil {
		return storage.SignedURL{}, apperr.Dependency("authorize file download", err)
	}
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.files.Lock(tx, fileID)
		if err != nil {
			return err
		}
		currentBinding, err := s.bindings.Lock(tx, bindingID)
		if err != nil {
			return err
		}
		if err := currentBinding.RequireOwner(fileID, caller.Service); err != nil {
			return err
		}
		if err := currentBinding.RequireActive(caller.Service, currentBinding.ResourceType, currentBinding.ResourceID); err != nil {
			return err
		}
		if err := current.RequireReady(); err != nil {
			return err
		}
		f = current
		return nil
	})
	if err != nil {
		return storage.SignedURL{}, apperr.Dependency("check pinned download", err)
	}
	deadline := s.clock.Now().Add(s.cfg.DownloadURLTTL)
	signed, err := s.storage.SignDownload(ctx, storage.Object{Key: f.StorageObjectKey, VersionID: f.StorageVersionID}, deadline)
	if err != nil {
		return storage.SignedURL{}, apperr.Dependency("sign pinned download", err)
	}
	if err := signed.RequireDeadline(deadline, s.clock.Now()); err != nil {
		return storage.SignedURL{}, apperr.New(apperr.Internal, "file_download_grant_invalid", "storage returned an invalid download grant", err)
	}
	return signed, nil
}
