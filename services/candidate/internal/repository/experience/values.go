package experience

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func values(s domain.Experience) ([]any, error) {
	return []any{s.ID, s.CandidateID, s.Employment.CompanyName, s.Employment.CompanyID, s.Employment.Title, s.Employment.Description, pgutil.Date(&s.Employment.StartedOn), pgutil.Date(s.Employment.EndedOn), s.Version, s.CreatedAt, s.UpdatedAt}, nil
}
