package resumecleanup

import (
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	fileport "github.com/krackl1n/careeria/services/candidate/internal/ports/file"
	ports "github.com/krackl1n/careeria/services/candidate/internal/ports/repository"
	serviceport "github.com/krackl1n/careeria/services/candidate/internal/ports/service"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/support"
)

type Dependencies struct {
	Jobs     ports.ResumeCleanup
	Resumes  ports.Resume
	Profiles ports.Profile
	Versions ports.ResumeVersion
	Files    fileport.Service
	Clock    support.Clock
}
type Policy struct {
	BatchSize         int
	Lease, RetryDelay time.Duration
}
type Service struct {
	deps   Dependencies
	policy Policy
}

func NewService(deps Dependencies, policy Policy) (*Service, error) {
	if deps.Jobs == nil || deps.Resumes == nil || deps.Profiles == nil || deps.Versions == nil || deps.Files == nil || deps.Clock == nil || policy.BatchSize < 1 || policy.BatchSize > 100 || policy.Lease <= 0 || policy.RetryDelay <= 0 {
		return nil, domain.ErrInvalid
	}
	return &Service{deps: deps, policy: policy}, nil
}

var _ serviceport.ResumeCleanup = (*Service)(nil)
