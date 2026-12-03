package app

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/clock"
	"github.com/krackl1n/careeria/idgen"
	queryrepo "github.com/krackl1n/careeria/services/candidate/internal/repository/candidateview"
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
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/candidateprofile"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/candidatequery"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/resumecleanup"
	"github.com/krackl1n/careeria/txmanager"
)

type FileClient interface {
	resume.FileService
	candidatequery.FileService
	resumecleanup.FileService
}

type App struct {
	dependencies      *Dependencies
	reader            *queryrepo.PostgresReader
	profiles          *profilerepo.PostgresRepository
	experiences       *experiencerepo.PostgresRepository
	educations        *educationrepo.PostgresRepository
	skills            *skillsetrepo.PostgresRepository
	preferences       *preferencesrepo.PostgresRepository
	resumes           *resumerepo.PostgresRepository
	resumeVersions    *resumeversionrepo.PostgresRepository
	resumePreferences *resumepreferencerepo.PostgresRepository
	cleanupJobs       *resumecleanuprepo.PostgresRepository
	outbox            *outboxrepo.PostgresRepository
	transactions      *txmanager.Manager[pgx.Tx]
	readTransactions  *txmanager.Manager[pgx.Tx]
	profile           *candidateprofile.Service
	query             *candidatequery.Service
	resume            *resume.Service
	cleanup           *resumecleanup.Service
	cleanupPolicy     resumecleanup.Policy
	files             FileClient
	authorization     candidatequery.Authorizer
	clock             clock.Clock
	ids               candidateprofile.IDGenerator
}

type Option func(*App)

func WithFiles(files FileClient) Option { return func(a *App) { a.files = files } }

func WithAuthorization(authorization candidatequery.Authorizer) Option {
	return func(a *App) { a.authorization = authorization }
}

func WithCleanupPolicy(policy resumecleanup.Policy) Option {
	return func(a *App) { a.cleanupPolicy = policy }
}

func WithProviders(c clock.Clock, ids candidateprofile.IDGenerator) Option {
	return func(a *App) {
		a.clock = c
		a.ids = ids
	}
}

func New(dependencies *Dependencies, options ...Option) (*App, error) {
	if dependencies == nil || dependencies.Postgres == nil {
		return nil, errors.New("candidate postgres client is required")
	}

	a := &App{
		dependencies: dependencies,
		clock:        clock.New(),
		ids:          idgen.NewUUID(),
	}
	for _, option := range options {
		option(a)
	}

	if a.clock == nil || a.ids == nil {
		return nil, errors.New("candidate clock and ID generator are required")
	}

	return a, nil
}
