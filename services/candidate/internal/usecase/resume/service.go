package resume

import (
	"errors"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/policy"
	fileport "github.com/krackl1n/careeria/services/candidate/internal/ports/file"
	ports "github.com/krackl1n/careeria/services/candidate/internal/ports/repository"
	serviceport "github.com/krackl1n/careeria/services/candidate/internal/ports/service"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/support"
)

type Dependencies struct {
	Core        support.Core
	Resumes     ports.Resume
	Versions    ports.ResumeVersion
	Preferences ports.ResumePreference
	Reader      ports.ProfileReader
	Cleanup     ports.ResumeCleanup
	Files       fileport.Service
}
type Service struct {
	deps   Dependencies
	limits policy.Limits
}

var errNoChange = errors.New("no resume changes")

func NewService(deps Dependencies, limits policy.Limits) (*Service, error) {
	if err := deps.Core.Validate(); err != nil {
		return nil, err
	}
	if err := limits.Validate(); err != nil {
		return nil, err
	}
	if deps.Resumes == nil || deps.Versions == nil || deps.Preferences == nil || deps.Reader == nil || deps.Cleanup == nil || deps.Files == nil {
		return nil, domain.ErrInvalid
	}
	limits.ResumeMediaTypes = append([]string(nil), limits.ResumeMediaTypes...)
	return &Service{deps: deps, limits: limits}, nil
}

var _ serviceport.Resume = (*Service)(nil)
