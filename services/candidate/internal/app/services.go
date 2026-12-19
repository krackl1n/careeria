package app

import (
	"fmt"
	hiringpb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	hiringaccess "github.com/krackl1n/careeria/services/candidate/internal/integrations/hiring"

	"github.com/krackl1n/careeria/services/candidate/internal/integrations/cleanupretry"
	eventadapter "github.com/krackl1n/careeria/services/candidate/internal/integrations/events"
	"github.com/krackl1n/careeria/services/candidate/internal/integrations/fingerprint"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/cleanupbinding"
	"github.com/krackl1n/careeria/services/candidate/internal/service/candidateaccess"
	"github.com/krackl1n/careeria/services/candidate/internal/service/candidatevisibility"
	creationservice "github.com/krackl1n/careeria/services/candidate/internal/service/creation"
	uploadservice "github.com/krackl1n/careeria/services/candidate/internal/service/resumeupload"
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
		Access:       candidateaccess.New(a.Profiles(), a.Resumes(), a.ResumeVersions(), a.clock),
		Events:       eventadapter.NewProfileRecorder(a.ids, a.clock, a.Outbox()),
		Creations:    creationservice.New(a.CreationRequests(), a.Profiles(), a.Experiences(), a.Educations()),
		Fingerprints: fingerprint.Fingerprint{},
		Profiles:     a.Profiles(),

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
	if a.files == nil {
		return nil, fmt.Errorf("candidate file provider is required")
	}

	if a.resume != nil {
		return a.resume, nil
	}

	uploads := uploadservice.New(uploadservice.Dependencies{
		Transactions: a.Transactions(),
		Profiles:     a.Profiles(),
		Resumes:      a.Resumes(),
		Versions:     a.ResumeVersions(),
		Cleanup:      a.CleanupJobs(),
		Files:        a.files,
		Clock:        a.clock,
		Events:       eventadapter.NewResumeRecorder(a.ids, a.clock, a.Outbox()),
		Access:       candidateaccess.New(a.Profiles(), a.Resumes(), a.ResumeVersions(), a.clock),
	})
	service, err := resume.NewService(resume.Dependencies{
		Uploads:      uploads,
		Bindings:     cleanupbinding.NewPostgresRepository(a.dependencies.Postgres),
		Access:       candidateaccess.New(a.Profiles(), a.Resumes(), a.ResumeVersions(), a.clock),
		Events:       eventadapter.NewResumeRecorder(a.ids, a.clock, a.Outbox()),
		Fingerprints: fingerprint.Fingerprint{},

		Transactions: a.Transactions(),
		Clock:        a.clock,
		IDs:          a.ids,
		Resumes:      a.Resumes(),
		Versions:     a.ResumeVersions(),
		Preferences:  a.ResumePreferences(),
		Reader:       a.Reader(),
		Files:        a.files,
	})
	if err != nil {
		return nil, err
	}

	a.resume = service
	return service, nil
}

func (a *App) Query() (*candidatequery.Service, error) {
	if a.files == nil {
		return nil, fmt.Errorf("candidate file provider is required")
	}

	if a.query != nil {
		return a.query, nil
	}

	var submissions candidatequery.SubmissionAccess
	if a.dependencies.HiringConnection != nil {
		submissions = hiringaccess.Access{Client: hiringpb.NewApplicationServiceClient(a.dependencies.HiringConnection)}
	}
	service, err := candidatequery.NewService(candidatequery.Dependencies{
		Submissions:  submissions,
		Transactions: a.ReadTransactions(),
		Profiles:     a.Profiles(),
		Resumes:      a.Resumes(),
		Versions:     a.ResumeVersions(),
		Reader:       a.Reader(),
		Access: candidatevisibility.Visibility{
			Profiles:   a.Profiles(),
			Authorizer: a.authorization,
		},
		Files: a.files,
	})
	if err != nil {
		return nil, err
	}

	a.query = service
	return service, nil
}

func (a *App) Cleanup() (*resumecleanup.Service, error) {
	if a.files == nil {
		return nil, fmt.Errorf("candidate file provider is required")
	}

	if a.cleanup != nil {
		return a.cleanup, nil
	}

	retrySchedule, err := cleanupretry.New(a.dependencies.Config.CleanupRetry)
	if err != nil {
		return nil, err
	}
	options := a.cleanupOptions
	if options.BatchSize == 0 {
		options = resumecleanup.Options{
			BatchSize: a.dependencies.Config.Cleanup.BatchSize,
			Lease:     a.dependencies.Config.Cleanup.Lease,
		}
	}
	service, err := resumecleanup.NewService(resumecleanup.Dependencies{
		Transactions: a.Transactions(),
		IDs:          a.ids,
		Jobs:         a.CleanupJobs(),
		Bindings:     cleanupbinding.NewPostgresRepository(a.dependencies.Postgres),
		Retry:        retrySchedule,
		Files:        a.files,
		Clock:        a.clock,
	}, options)
	if err != nil {
		return nil, err
	}

	a.cleanup = service
	return service, nil
}
