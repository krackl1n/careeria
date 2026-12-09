package app

import (
	"github.com/jackc/pgx/v5"
	queryrepo "github.com/krackl1n/careeria/services/candidate/internal/repository/candidateview"
	creationrepo "github.com/krackl1n/careeria/services/candidate/internal/repository/creationrequest"
	educationrepo "github.com/krackl1n/careeria/services/candidate/internal/repository/education"
	experiencerepo "github.com/krackl1n/careeria/services/candidate/internal/repository/experience"
	outboxrepo "github.com/krackl1n/careeria/services/candidate/internal/repository/outbox"
	preferencesrepo "github.com/krackl1n/careeria/services/candidate/internal/repository/preferences"
	profilerepo "github.com/krackl1n/careeria/services/candidate/internal/repository/profile"
	resumerepo "github.com/krackl1n/careeria/services/candidate/internal/repository/resume"
	resumecleanuprepo "github.com/krackl1n/careeria/services/candidate/internal/repository/resumecleanup"
	resumepreferencerepo "github.com/krackl1n/careeria/services/candidate/internal/repository/resumepreference"
	resumeversionrepo "github.com/krackl1n/careeria/services/candidate/internal/repository/resumeversion"
	skillsetrepo "github.com/krackl1n/careeria/services/candidate/internal/repository/skillset"
	"github.com/krackl1n/careeria/txmanager"
)

func (a *App) Reader() *queryrepo.PostgresReader {
	if a.reader == nil {
		a.reader = queryrepo.NewPostgresReader(a.dependencies.Postgres)
	}

	return a.reader
}

func (a *App) Profiles() *profilerepo.PostgresRepository {
	if a.profiles == nil {
		a.profiles = profilerepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.profiles
}

func (a *App) Experiences() *experiencerepo.PostgresRepository {
	if a.experiences == nil {
		a.experiences = experiencerepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.experiences
}

func (a *App) Educations() *educationrepo.PostgresRepository {
	if a.educations == nil {
		a.educations = educationrepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.educations
}

func (a *App) Skills() *skillsetrepo.PostgresRepository {
	if a.skills == nil {
		a.skills = skillsetrepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.skills
}

func (a *App) Preferences() *preferencesrepo.PostgresRepository {
	if a.preferences == nil {
		a.preferences = preferencesrepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.preferences
}

func (a *App) Resumes() *resumerepo.PostgresRepository {
	if a.resumes == nil {
		a.resumes = resumerepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.resumes
}

func (a *App) ResumeVersions() *resumeversionrepo.PostgresRepository {
	if a.resumeVersions == nil {
		a.resumeVersions = resumeversionrepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.resumeVersions
}

func (a *App) ResumePreferences() *resumepreferencerepo.PostgresRepository {
	if a.resumePreferences == nil {
		a.resumePreferences = resumepreferencerepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.resumePreferences
}

func (a *App) CleanupJobs() *resumecleanuprepo.PostgresRepository {
	if a.cleanupJobs == nil {
		a.cleanupJobs = resumecleanuprepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.cleanupJobs
}

func (a *App) Outbox() *outboxrepo.PostgresRepository {
	if a.outbox == nil {
		a.outbox = outboxrepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.outbox
}

func (a *App) Transactions() *txmanager.Manager[pgx.Tx] {
	if a.transactions == nil {
		a.transactions = txmanager.New[pgx.Tx](a.dependencies.Postgres)
	}

	return a.transactions
}

func (a *App) ReadTransactions() *txmanager.Manager[pgx.Tx] {
	if a.readTransactions == nil {
		a.readTransactions = txmanager.New[pgx.Tx](readOnly{Client: a.dependencies.Postgres})
	}

	return a.readTransactions
}

func (a *App) CreationRequests() *creationrepo.PostgresRepository {
	if a.requests == nil {
		a.requests = creationrepo.NewPostgresRepository(a.dependencies.Postgres)
	}
	return a.requests
}
