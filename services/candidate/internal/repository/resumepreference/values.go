package resumepreference

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
)

func values(s domain.Preference) ([]any, error) {
	return []any{s.CandidateID, s.PrimaryResumeID, s.Version, s.CreatedAt, s.UpdatedAt}, nil
}
