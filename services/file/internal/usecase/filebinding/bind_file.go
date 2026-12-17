package filebinding

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) BindFile(
	ctx context.Context,
	caller access.Caller,
	fileID, operationID uuid.UUID,
	expectedFile int64,
	resourceType string,
	resourceID uuid.UUID,
) (*binding.Binding, int64, error) {
	if err := caller.RequireTrusted(); err != nil {
		return nil, 0, apperr.Domain("check binding caller", err)
	}
	f, err := s.files.GetByID(ctx, fileID)
	if err != nil {
		return nil, 0, apperr.Dependency("read binding file", err)
	}
	resource := access.Resource{
		FileID:          f.ID,
		OwnerIdentityID: f.OwnerIdentityID,
		Purpose:         f.Purpose,
		OwnerService:    caller.Service,
		ResourceType:    resourceType,
		ResourceID:      resourceID,
	}
	if err := s.authorizer.Authorize(ctx, caller, resource, access.BindFile); err != nil {
		return nil, 0, apperr.Dependency("authorize file binding", err)
	}
	var result *binding.Binding
	var version int64
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.files.Lock(tx, fileID)
		if err != nil {
			return err
		}
		id, err := s.bindings.FindBindOperation(tx, caller.Service, operationID)
		if err == nil {
			b, err := s.bindings.Lock(tx, id)
			if err != nil {
				return err
			}
			if err := b.MatchBind(caller.Service, fileID, resourceID, operationID, resourceType); err != nil {
				return err
			}
			result = b
			version = current.Version
			return nil
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return err
		}
		if err := current.RequireReady(); err != nil {
			return err
		}
		before := current.Version
		now := s.clock.Now()
		if err := current.GuardBindingChange(expectedFile, now); err != nil {
			return err
		}
		b, err := binding.New(s.ids.New(), fileID, resourceID, operationID, caller.Service, resourceType, now)
		if err != nil {
			return err
		}
		if err := s.bindings.Create(tx, b); err != nil {
			return fmt.Errorf("create resource binding: %w", err)
		}
		if err := b.Activate(now); err != nil {
			return err
		}
		if err := s.bindings.Update(tx, b, 1); err != nil {
			return err
		}
		if err := s.files.Update(tx, current, before); err != nil {
			return err
		}
		result = b
		version = current.Version
		return nil
	})
	if err != nil {
		return nil, 0, apperr.Dependency("bind file transaction", err)
	}
	return result, version, nil
}
