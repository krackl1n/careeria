package fileupload

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
	"github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) BeginUpload(
	ctx context.Context,
	caller access.Caller,
	operationID, ownerID uuid.UUID,
	purpose, filename, resourceType string,
	resourceID uuid.UUID,
	declared content.Declaration,
) (readmodel.Upload, *storage.SignedURL, error) {
	if err := caller.RequireTrusted(); err != nil {
		return readmodel.Upload{}, nil, apperr.Domain("check upload caller", err)
	}
	p, err := s.policies.ForPurpose(purpose)
	if err != nil {
		return readmodel.Upload{}, nil, apperr.Domain("resolve upload purpose", err)
	}
	if err := p.Validate(); err != nil {
		return readmodel.Upload{}, nil, apperr.Domain("validate purpose policy", err)
	}
	resource := access.Resource{OwnerIdentityID: ownerID, Purpose: purpose, OwnerService: caller.Service, ResourceType: resourceType, ResourceID: resourceID}
	if err := s.authorizer.Authorize(ctx, caller, resource, access.BeginUpload); err != nil {
		return readmodel.Upload{}, nil, apperr.Dependency("authorize upload creation", err)
	}
	hash, err := s.hasher.Hash(ownerID, purpose, filename, resourceType, resourceID, declared)
	if err != nil {
		return readmodel.Upload{}, nil, apperr.Dependency("hash upload attributes", err)
	}
	id, err := s.sessions.FindBeginOperation(ctx, caller.Service, operationID)
	if errors.Is(err, domain.ErrNotFound) {
		now := s.clock.Now()
		fileID := s.ids.New()
		f, newErr := file.New(fileID, ownerID, purpose, filename, fileID.String(), declared, now)
		if newErr != nil {
			return readmodel.Upload{}, nil, apperr.Domain("create file", newErr)
		}
		b, newErr := binding.New(s.ids.New(), f.ID, resourceID, s.ids.New(), caller.Service, resourceType, now)
		if newErr != nil {
			return readmodel.Upload{}, nil, apperr.Domain("create initial binding", newErr)
		}
		session, newErr := uploadsession.New(s.ids.New(), f.ID, b.ID, operationID, caller.Service, hash, now.Add(s.cfg.SessionTTL), now)
		if newErr != nil {
			return readmodel.Upload{}, nil, apperr.Domain("create upload session", newErr)
		}
		err = s.transactions.Do(ctx, func(tx context.Context) error {
			if err := s.files.Create(tx, f); err != nil {
				return fmt.Errorf("save upload file: %w", err)
			}
			if err := s.bindings.Create(tx, b); err != nil {
				return fmt.Errorf("save initial binding: %w", err)
			}
			return s.sessions.Create(tx, session)
		})
		if err == nil {
			id = session.ID
		} else if errors.Is(err, domain.ErrAlreadyExists) {
			id, err = s.sessions.FindBeginOperation(ctx, caller.Service, operationID)
		}
	}
	if err != nil {
		return readmodel.Upload{}, nil, apperr.Dependency("persist upload operation", err)
	}
	result, err := s.readUpload(ctx, id)
	if err != nil {
		return readmodel.Upload{}, nil, err
	}
	if err := result.RequireCaller(caller); err != nil {
		return readmodel.Upload{}, nil, apperr.Domain("check upload scope", err)
	}
	if err := result.Session.MatchBegin(caller.Service, operationID, hash); err != nil {
		return readmodel.Upload{}, nil, apperr.Domain("match upload replay", err)
	}
	if result.Session.State != uploadsession.Initializing && result.Session.State != uploadsession.Uploading {
		return result, nil, nil
	}
	multipart := storage.Multipart{ObjectKey: result.File.StorageObjectKey, UploadID: result.Session.MultipartUploadID, OperationID: result.Session.ID}
	if result.Session.State == uploadsession.Initializing {
		multipart.UploadID, err = s.storage.EnsureMultipart(ctx, multipart)
		if err != nil {
			return readmodel.Upload{}, nil, apperr.Dependency("initialize multipart upload", err)
		}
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
		b, err := s.bindings.Lock(tx, session.InitialBindingID)
		if err != nil {
			return err
		}
		current := readmodel.Upload{File: f, Session: session, Binding: b}
		if err := current.RequireCaller(caller); err != nil {
			return err
		}
		if err := session.MatchBegin(caller.Service, operationID, hash); err != nil {
			return err
		}
		if session.State != uploadsession.Initializing && session.State != uploadsession.Uploading {
			result = current
			return nil
		}
		if err := f.RequireUploading(); err != nil {
			return err
		}
		if err := b.RequirePending(); err != nil {
			return err
		}
		before := session.Version
		now := s.clock.Now()
		if session.State == uploadsession.Initializing {
			if err := session.Initialize(multipart.UploadID, now); err != nil {
				return err
			}
		}
		multipart.UploadID = session.MultipartUploadID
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
		result = current
		return nil
	})
	if err != nil {
		return readmodel.Upload{}, nil, apperr.Dependency("record initial upload grant", err)
	}
	if deadline.IsZero() {
		return result, nil, nil
	}
	signed, err := s.storage.SignUploadPart(ctx, multipart, 1, deadline)
	if err != nil {
		return readmodel.Upload{}, nil, apperr.Dependency("sign first upload part", err)
	}
	if err := signed.RequireDeadline(deadline, s.clock.Now()); err != nil {
		return readmodel.Upload{}, nil, apperr.New(apperr.Internal, "file_upload_grant_invalid", "storage returned an invalid upload grant", err)
	}
	return result, &signed, nil
}
