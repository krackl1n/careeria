package education

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func values(s domain.Education) ([]any, error) {
	return []any{s.ID, s.CandidateID, s.Studies.Institution, s.Studies.Program, s.Studies.Degree, s.Studies.FieldOfStudy, pgutil.Date(s.Studies.StartedOn), pgutil.Date(s.Studies.EndedOn), s.Version, s.CreatedAt, s.UpdatedAt}, nil
}
