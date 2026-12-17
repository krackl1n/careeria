package filebinding

import (
	"context"
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) InspectFileForBinding(ctx context.Context, caller access.Caller, fileID uuid.UUID, resourceType string, resourceID uuid.UUID) (*file.File, error) {
	if err := caller.RequireTrusted(); err != nil {
		return nil, apperr.Domain("check inspection caller", err)
	}
	f, err := s.files.GetByID(ctx, fileID)
	if err != nil {
		return nil, apperr.Dependency("inspect binding file", err)
	}
	resource := access.Resource{FileID: f.ID, OwnerIdentityID: f.OwnerIdentityID, Purpose: f.Purpose, OwnerService: caller.Service, ResourceType: resourceType, ResourceID: resourceID}
	if err := s.authorizer.Authorize(ctx, caller, resource, access.BindFile); err != nil {
		return nil, apperr.Dependency("authorize binding inspection", err)
	}
	return f, nil
}
