package candidatequery

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/policy"
	authport "github.com/krackl1n/careeria/services/candidate/internal/ports/authorization"
	fileport "github.com/krackl1n/careeria/services/candidate/internal/ports/file"
	ports "github.com/krackl1n/careeria/services/candidate/internal/ports/repository"
	serviceport "github.com/krackl1n/careeria/services/candidate/internal/ports/service"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/support"
)

type Dependencies struct {
	Profiles   ports.Profile
	Resumes    ports.Resume
	Versions   ports.ResumeVersion
	Reader     ports.ProfileReader
	Authorizer authport.Authorizer
	Files      fileport.Service
	Clock      support.Clock
}
type Service struct {
	deps   Dependencies
	limits policy.Limits
}

func NewService(deps Dependencies, limits policy.Limits) (*Service, error) {
	if deps.Profiles == nil || deps.Resumes == nil || deps.Versions == nil || deps.Reader == nil || deps.Authorizer == nil || deps.Files == nil || deps.Clock == nil {
		return nil, domain.ErrInvalid
	}
	if err := limits.Validate(); err != nil {
		return nil, err
	}
	return &Service{deps: deps, limits: limits}, nil
}

var _ serviceport.CandidateQuery = (*Service)(nil)
