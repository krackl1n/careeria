package filebinding

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) ResolveRetainedFiles(ctx context.Context, caller access.Caller, resourceType string, resourceID uuid.UUID, purpose string, ids []uuid.UUID) ([]readmodel.RetainedFile, error) {
	if err := caller.RequireTrusted(); err != nil {
		return nil, apperr.Domain("check retention caller", err)
	}

	files, err := s.bindings.ListRetained(ctx, caller.Service, resourceType, resourceID, purpose, ids)
	if err != nil {
		return nil, apperr.Dependency("resolve retained files", err)
	}
	if len(files) != len(ids) || len(files) == 0 {
		return nil, apperr.Domain("require all active resource bindings", domain.ErrNotFound)
	}

	for _, f := range files {
		resource := access.Resource{
			FileID:          f.FileID,
			BindingID:       f.BindingID,
			OwnerIdentityID: f.OwnerIdentityID,
			Purpose:         purpose,
			OwnerService:    caller.Service,
			ResourceType:    resourceType,
			ResourceID:      resourceID,
		}
		if err := s.authorizer.Authorize(ctx, caller, resource, access.ReadFile); err != nil {
			return nil, apperr.Dependency("authorize retained file", err)
		}
	}
	return files, nil
}
