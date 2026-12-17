package access

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

type Caller struct {
	IdentityID uuid.UUID
	Service    string
}

func (c Caller) RequireTrusted() error {
	if c.IdentityID == uuid.Nil || strings.TrimSpace(c.Service) == "" {
		return fmt.Errorf("%w: trusted service identity is required", domain.ErrForbidden)
	}
	return nil
}

func (c Caller) RequireService(service string) error {
	if err := c.RequireTrusted(); err != nil {
		return err
	}
	if c.Service != service {
		return fmt.Errorf("%w: service identity differs", domain.ErrForbidden)
	}
	return nil
}

type Action string

const (
	BeginUpload    Action = "begin_upload"
	ReadUpload     Action = "read_upload"
	WriteUpload    Action = "write_upload"
	CompleteUpload Action = "complete_upload"
	CancelUpload   Action = "cancel_upload"
	ReadFile       Action = "read_file"
	BindFile       Action = "bind_file"
	ReleaseBinding Action = "release_binding"
	DownloadFile   Action = "download_file"
)

type Resource struct {
	FileID          uuid.UUID
	BindingID       uuid.UUID
	OwnerIdentityID uuid.UUID
	Purpose         string
	OwnerService    string
	ResourceType    string
	ResourceID      uuid.UUID
}
