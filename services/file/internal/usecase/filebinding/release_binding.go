package filebinding

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) ReleaseBinding(ctx context.Context, caller access.Caller, fileID, bindingID, operationID uuid.UUID, expectedFile, expectedBinding int64) (*binding.Binding, int64, error) {
	if err := caller.RequireTrusted(); err != nil {
		return nil, 0, apperr.Domain("check release caller", err)
	}
	f, err := s.files.GetByID(ctx, fileID)
	if err != nil {
		return nil, 0, apperr.Dependency("read release file", err)
	}
	b, err := s.bindings.GetByID(ctx, bindingID)
	if err != nil {
		return nil, 0, apperr.Dependency("read released binding", err)
	}
	if err := b.RequireOwner(fileID, caller.Service); err != nil {
		return nil, 0, apperr.Domain("check release scope", err)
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
	if err := s.authorizer.Authorize(ctx, caller, resource, access.ReleaseBinding); err != nil {
		return nil, 0, apperr.Dependency("authorize binding release", err)
	}
	var result *binding.Binding
	var version int64
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.files.Lock(tx, fileID)
		if err != nil {
			return err
		}
		b, err := s.bindings.Lock(tx, bindingID)
		if err != nil {
			return err
		}
		if err := b.RequireOwner(fileID, caller.Service); err != nil {
			return err
		}
		now := s.clock.Now()
		beforeFile, beforeBinding := current.Version, b.Version
		if b.Status == binding.Released {
			if _, err := b.Release(caller.Service, operationID, now); err != nil {
				return err
			}
			result = b
			version = current.Version
			return nil
		}
		if err := b.ExpectVersion(expectedBinding); err != nil {
			return err
		}
		if err := current.GuardBindingChange(expectedFile, now); err != nil {
			return err
		}
		if _, err := b.Release(caller.Service, operationID, now); err != nil {
			return err
		}
		if err := s.bindings.Update(tx, b, beforeBinding); err != nil {
			return err
		}
		counts, err := s.bindings.CountHoldingMany(tx, []uuid.UUID{fileID})
		if err != nil {
			return err
		}
		protected, err := s.sessions.HasOpenMany(tx, []uuid.UUID{fileID})
		if err != nil {
			return err
		}
		if counts[fileID] == 0 && !protected[fileID] {
			if err := current.BeginDeleting(counts[fileID], protected[fileID], now); err != nil {
				return err
			}
			horizons, err := s.sessions.WriteHorizons(tx, []uuid.UUID{fileID})
			if err != nil {
				return err
			}
			deadline := s.retention.NotBefore(horizons[fileID], now)
			job, err := cleanup.New(s.ids.New(), fileID, s.ids.New(), "UNREFERENCED", deadline, now)
			if err != nil {
				return err
			}
			if err := s.jobs.Create(tx, job); err != nil {
				return err
			}
		}
		if err := s.files.Update(tx, current, beforeFile); err != nil {
			return err
		}
		result = b
		version = current.Version
		return nil
	})
	if err != nil {
		return nil, 0, apperr.Dependency("release binding transaction", err)
	}
	return result, version, nil
}
