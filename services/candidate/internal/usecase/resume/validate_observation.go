package resume

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	file "github.com/krackl1n/careeria/services/candidate/internal/file"
)

func (s *Service) validateObservation(o file.Observation, p profile.Profile, v resumeversion.Version) error {
	if !o.Resolved || !o.Exists || o.OperationID != v.OperationID || o.IdentityID != p.IdentityID || o.CandidateID != p.ID || o.ResumeVersionID != v.ID || o.Purpose != file.Purpose || o.FileID == uuid.Nil {
		return domain.ErrDependency
	}

	if v.FileID != nil && *v.FileID != o.FileID {
		return domain.ErrDependency
	}

	switch o.Status {
	case resumeversion.Uploading, resumeversion.Checking, resumeversion.Rejected, resumeversion.Expired:
	case resumeversion.Ready:
		if !o.BindingVerified || o.Metadata == nil || o.Metadata.Validate() != nil {
			return domain.ErrDependency
		}
	default:
		return domain.ErrDependency
	}

	return nil
}
