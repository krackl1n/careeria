package app

import (
	"github.com/krackl1n/careeria/clock"
	"github.com/krackl1n/careeria/idgen"
	"github.com/krackl1n/careeria/services/candidate/internal/config"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/policy"
	authport "github.com/krackl1n/careeria/services/candidate/internal/ports/authorization"
	fileport "github.com/krackl1n/careeria/services/candidate/internal/ports/file"
	serviceport "github.com/krackl1n/careeria/services/candidate/internal/ports/service"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/candidateprofile"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/candidatequery"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/resumecleanup"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/support"
)

type Services struct {
	Profile serviceport.CandidateProfile
	Query   serviceport.CandidateQuery
	Resume  serviceport.Resume
	Cleanup serviceport.ResumeCleanup
}

// NewServices requires real domain adapters; no permissive or fake fallback is installed.
func NewServices(repos *Repositories, files fileport.Service, access authport.Authorizer, limits config.Limits, cleanup resumecleanup.Policy) (*Services, error) {
	return NewServicesWithProviders(repos, files, access, limits, cleanup, clock.New(), idgen.NewUUID())
}

func NewServicesWithProviders(repos *Repositories, files fileport.Service, access authport.Authorizer, limits config.Limits, cleanup resumecleanup.Policy, c support.Clock, ids support.IDs) (*Services, error) {
	if repos == nil {
		return nil, domain.ErrInvalid
	}
	p := policy.Limits{ProfileLinks: limits.ProfileLinks, Skills: limits.Skills, PreferenceItems: limits.PreferenceItems, ResumeMaxBytes: limits.ResumeMaxBytes, ResumeMediaTypes: append([]string(nil), limits.ResumeMediaTypes...), DownloadTTL: limits.DownloadTTL}
	core := support.Core{Profiles: repos.Profiles, Outbox: repos.Outbox, Transactions: repos.Transactions, Clock: c, IDs: ids}
	profiles, err := candidateprofile.NewService(candidateprofile.Dependencies{Core: core, Experiences: repos.Experiences, Educations: repos.Educations, Skills: repos.Skills, Preferences: repos.Preferences, ResumePreferences: repos.ResumePreferences}, p)
	if err != nil {
		return nil, err
	}
	resumes, err := resume.NewService(resume.Dependencies{Core: core, Resumes: repos.Resumes, Versions: repos.ResumeVersions, Preferences: repos.ResumePreferences, Reader: repos.Reader, Cleanup: repos.Cleanup, Files: files}, p)
	if err != nil {
		return nil, err
	}
	queries, err := candidatequery.NewService(candidatequery.Dependencies{Profiles: repos.Profiles, Resumes: repos.Resumes, Versions: repos.ResumeVersions, Reader: repos.Reader, Authorizer: access, Files: files, Clock: c}, p)
	if err != nil {
		return nil, err
	}
	jobs, err := resumecleanup.NewService(resumecleanup.Dependencies{Jobs: repos.Cleanup, Profiles: repos.Profiles, Resumes: repos.Resumes, Versions: repos.ResumeVersions, Files: files, Clock: c}, cleanup)
	if err != nil {
		return nil, err
	}
	return &Services{Profile: profiles, Resume: resumes, Query: queries, Cleanup: jobs}, nil
}
