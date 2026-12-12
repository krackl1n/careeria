package fileupload

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) GetFileStatus(ctx context.Context, caller access.Caller, fileID, bindingID uuid.UUID) (*file.File, error) {
	if err := caller.RequireTrusted(); err != nil {
		return nil, apperr.Domain("check file observer", err)
	}
	f, err := s.files.GetByID(ctx, fileID)
	if err != nil {
		return nil, apperr.Dependency("read file state", err)
	}
	b, err := s.bindings.GetByID(ctx, bindingID)
	if err != nil {
		return nil, apperr.Dependency("read observation binding", err)
	}
	if err := b.RequireOwner(f.ID, caller.Service); err != nil {
		return nil, apperr.Domain("check observation scope", err)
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
	if err := s.authorizer.Authorize(ctx, caller, resource, access.ReadFile); err != nil {
		return nil, apperr.Dependency("authorize file status", err)
	}
	return f, nil
}
