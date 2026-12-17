package filebinding

import (
	"context"
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) GetFileBinding(ctx context.Context, caller access.Caller, fileID, bindingID uuid.UUID) (*file.File, *binding.Binding, error) {
	if err := caller.RequireTrusted(); err != nil {
		return nil, nil, apperr.Domain("check binding lookup caller", err)
	}
	b, err := s.bindings.GetByID(ctx, bindingID)
	if err != nil {
		return nil, nil, apperr.Dependency("get resource binding", err)
	}
	if err := b.RequireOwner(fileID, caller.Service); err != nil {
		return nil, nil, apperr.Domain("check binding scope", err)
	}
	f, err := s.files.GetByID(ctx, fileID)
	if err != nil {
		return nil, nil, apperr.Dependency("get binding file", err)
	}
	resource := access.Resource{FileID: f.ID, BindingID: b.ID, OwnerIdentityID: f.OwnerIdentityID, Purpose: f.Purpose, OwnerService: b.OwnerService, ResourceType: b.ResourceType, ResourceID: b.ResourceID}
	if err := s.authorizer.Authorize(ctx, caller, resource, access.ReadFile); err != nil {
		return nil, nil, apperr.Dependency("authorize binding lookup", err)
	}
	return f, b, nil
}
