package app

import (
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/candidateprofile"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/candidatequery"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/resumecleanup"
)

func (a *App) Profile() (*candidateprofile.Service, error) {
	if a.profile != nil {
		return a.profile, nil
	}

	service, err := candidateprofile.NewService(candidateprofile.Dependencies{
		Profiles:          a.Profiles(),
		Outbox:            a.Outbox(),
		Transactions:      a.Transactions(),
		Clock:             a.clock,
		IDs:               a.ids,
		Experiences:       a.Experiences(),
		Educations:        a.Educations(),
		Skills:            a.Skills(),
		Preferences:       a.Preferences(),
		ResumePreferences: a.ResumePreferences(),
	})
	if err != nil {
		return nil, err
	}

	a.profile = service
	return service, nil
}

func (a *App) Resume() (*resume.Service, error) {
	if a.resume != nil {
		return a.resume, nil
	}

	service, err := resume.NewService(resume.Dependencies{
		Profiles:     a.Profiles(),
		Outbox:       a.Outbox(),
		Transactions: a.Transactions(),
		Clock:        a.clock,
		IDs:          a.ids,
		Resumes:      a.Resumes(),
		Versions:     a.ResumeVersions(),
		Preferences:  a.ResumePreferences(),
		Reader:       a.Reader(),
		Cleanup:      a.CleanupJobs(),
		Files:        a.files,
	}, a.dependencies.Config.Limits)
	if err != nil {
		return nil, err
	}

	a.resume = service
	return service, nil
}

func (a *App) Query() (*candidatequery.Service, error) {
	if a.query != nil {
		return a.query, nil
	}

	service, err := candidatequery.NewService(candidatequery.Dependencies{
		Profiles:   a.Profiles(),
		Resumes:    a.Resumes(),
		Versions:   a.ResumeVersions(),
		Reader:     a.Reader(),
		Authorizer: a.authorization,
		Files:      a.files,
		Clock:      a.clock,
	}, a.dependencies.Config.Limits)
	if err != nil {
		return nil, err
	}

	a.query = service
	return service, nil
}

func (a *App) Cleanup() (*resumecleanup.Service, error) {
	if a.cleanup != nil {
		return a.cleanup, nil
	}

	service, err := resumecleanup.NewService(resumecleanup.Dependencies{
		Jobs:     a.CleanupJobs(),
		Profiles: a.Profiles(),
		Resumes:  a.Resumes(),
		Versions: a.ResumeVersions(),
		Files:    a.files,
		Clock:    a.clock,
	}, a.cleanupPolicy)
	if err != nil {
		return nil, err
	}

	a.cleanup = service
	return service, nil
}
