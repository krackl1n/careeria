package experience

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func values(s domain.State) ([]any, error) {
	return []any{s.ID, s.CandidateID, s.Details.CompanyName, s.Details.CompanyID, s.Details.Title, s.Details.Description, pgutil.Date(&s.Details.StartedOn), pgutil.Date(s.Details.EndedOn), s.Version, s.CreatedAt, s.UpdatedAt}, nil
}
