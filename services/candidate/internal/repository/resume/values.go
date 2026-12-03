package resume

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
)

func values(s domain.Resume) ([]any, error) {
	return []any{s.ID, s.CandidateID, s.Title, s.Language, s.Lifecycle, s.ActiveVersionID, s.Version, s.CreatedAt, s.UpdatedAt}, nil
}
