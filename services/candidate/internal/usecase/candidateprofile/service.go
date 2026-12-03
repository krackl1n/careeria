package candidateprofile

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/policy"
	ports "github.com/krackl1n/careeria/services/candidate/internal/ports/repository"
	serviceport "github.com/krackl1n/careeria/services/candidate/internal/ports/service"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/support"
)

type Dependencies struct {
	Core              support.Core
	Experiences       ports.Experience
	Educations        ports.Education
	Skills            ports.SkillSet
	Preferences       ports.Preferences
	ResumePreferences ports.ResumePreference
}
type Service struct {
	deps   Dependencies
	limits policy.Limits
}

func NewService(deps Dependencies, limits policy.Limits) (*Service, error) {
	if err := deps.Core.Validate(); err != nil {
		return nil, err
	}
	if err := limits.Validate(); err != nil {
		return nil, err
	}
	if deps.Experiences == nil || deps.Educations == nil || deps.Skills == nil || deps.Preferences == nil || deps.ResumePreferences == nil {
		return nil, domain.ErrInvalid
	}
	return &Service{deps: deps, limits: limits}, nil
}

var _ serviceport.CandidateProfile = (*Service)(nil)
