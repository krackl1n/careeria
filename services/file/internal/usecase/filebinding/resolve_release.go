package filebinding

import (
	"context"
	"errors"
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) ResolveBindingRelease(ctx context.Context, caller access.Caller, fileID, bindID, releaseID uuid.UUID, resourceType string, resourceID uuid.UUID) (*file.File, *binding.Binding, error) {
	f, err := s.InspectFileForBinding(ctx, caller, fileID, resourceType, resourceID)
	if err != nil {
		return nil, nil, err
	}
	resource := access.Resource{FileID: f.ID, OwnerIdentityID: f.OwnerIdentityID, Purpose: f.Purpose, OwnerService: caller.Service, ResourceType: resourceType, ResourceID: resourceID}
	if err := s.authorizer.Authorize(ctx, caller, resource, access.ReleaseBinding); err != nil {
		return nil, nil, apperr.Dependency("authorize binding cancellation", err)
	}
	var b *binding.Binding
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.files.Lock(tx, fileID)
		if err != nil {
			return err
		}
		f = current
		id, err := s.bindings.FindBindOperation(tx, caller.Service, bindID)
		if err == nil {
			b, err = s.bindings.Lock(tx, id)
			if err != nil {
				return err
			}
			return b.MatchBind(caller.Service, fileID, resourceID, bindID, resourceType)
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return err
		}
		now := s.clock.Now()
		b, err = binding.New(s.ids.New(), fileID, resourceID, bindID, caller.Service, resourceType, now)
		if err != nil {
			return err
		}
		if err := s.bindings.Create(tx, b); err != nil {
			return err
		}
		if _, err := b.Release(caller.Service, releaseID, now); err != nil {
			return err
		}
		return s.bindings.Update(tx, b, 1)
	})
	if err != nil {
		return nil, nil, apperr.Dependency("resolve binding cancellation", err)
	}
	if b.Status == binding.Released {
		if _, err := b.Release(caller.Service, releaseID, s.clock.Now()); err != nil {
			return nil, nil, apperr.Domain("match cancellation replay", err)
		}
		return f, b, nil
	}
	released, _, err := s.ReleaseBinding(ctx, caller, fileID, b.ID, releaseID, f.Version, b.Version)
	if err != nil {
		return nil, nil, err
	}
	f, err = s.files.GetByID(ctx, fileID)
	if err != nil {
		return nil, nil, apperr.Dependency("reload released binding file", err)
	}
	return f, released, nil
}
