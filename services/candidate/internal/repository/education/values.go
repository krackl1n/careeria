package education

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func values(s domain.State) ([]any, error) {
	return []any{s.ID, s.CandidateID, s.Details.Institution, s.Details.Program, s.Details.Degree, s.Details.FieldOfStudy, pgutil.Date(s.Details.StartedOn), pgutil.Date(s.Details.EndedOn), s.Version, s.CreatedAt, s.UpdatedAt}, nil
}
