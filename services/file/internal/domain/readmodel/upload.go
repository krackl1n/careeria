package readmodel

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
)

type Upload struct {
	File    *file.File
	Session *uploadsession.Session
	Binding *binding.Binding
}

func (u Upload) RequireCaller(caller access.Caller) error {
	if u.File == nil || u.Session == nil || u.Binding == nil || u.Session.FileID != u.File.ID || u.Session.InitialBindingID != u.Binding.ID || u.Binding.FileID != u.File.ID || u.Binding.OwnerService != u.Session.CallerService {
		return fmt.Errorf("%w: upload association differs", domain.ErrInvalid)
	}
	return caller.RequireService(u.Session.CallerService)
}

func (u Upload) Resource() access.Resource {
	return access.Resource{
		FileID:          u.File.ID,
		BindingID:       u.Binding.ID,
		OwnerIdentityID: u.File.OwnerIdentityID,
		Purpose:         u.File.Purpose,
		OwnerService:    u.Binding.OwnerService,
		ResourceType:    u.Binding.ResourceType,
		ResourceID:      u.Binding.ResourceID,
	}
}
