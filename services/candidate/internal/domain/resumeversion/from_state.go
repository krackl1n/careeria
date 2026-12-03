package resumeversion

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func FromState(s State) (*Version, error) {
	if err := s.Revision.Validate(); err != nil {
		return nil, err
	}
	if value.IDs(s.ID, s.ResumeID, s.OperationID) != nil || s.Ordinal < 1 || !value.Text(s.RequestHash, 128) || !value.Text(s.OriginalFilename, 255) {
		return nil, domain.ErrInvalid
	}
	if s.FileID != nil && *s.FileID == uuid.Nil {
		return nil, domain.ErrInvalid
	}
	switch s.Status {
	case Checking:
		if s.FileID == nil || s.Verified != nil || s.ReadyAt != nil {
			return nil, domain.ErrInvalid
		}
	case Uploading, Rejected, Expired, Cancelled:
		if s.Verified != nil || s.ReadyAt != nil {
			return nil, domain.ErrInvalid
		}
	case Ready:
		if s.FileID == nil || s.Verified == nil || s.Verified.Validate() != nil || s.ReadyAt == nil || s.ReadyAt.Before(s.CreatedAt) || s.ReadyAt.After(s.UpdatedAt) {
			return nil, domain.ErrInvalid
		}
	default:
		return nil, domain.ErrInvalid
	}
	s = cloneState(s)
	return &Version{state: s}, nil
}
