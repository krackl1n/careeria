package resumeversion

import (
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

// BindFile consumes a trusted File Service response. Ownership/binding checks belong to the use case.
func (a *Version) BindFile(expected int64, fileID uuid.UUID, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	if a.state.Status != Uploading && a.state.Status != Checking {
		return domain.ErrState
	}
	if fileID == uuid.Nil {
		return domain.ErrInvalid
	}
	if a.state.FileID != nil {
		if *a.state.FileID == fileID {
			return nil
		}
		return domain.ErrState
	}
	a.state.FileID = value.Clone(&fileID)
	a.state.Advance(now)
	return nil
}
