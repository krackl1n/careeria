package app

import (
	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/postgres"
	ports "github.com/krackl1n/careeria/services/candidate/internal/ports/repository"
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
	"github.com/krackl1n/careeria/txmanager"
)

type Repositories struct {
	Transactions      ports.TransactionManager
	Reader            ports.ProfileReader
	Profiles          ports.Profile
	Experiences       ports.Experience
	Educations        ports.Education
	Skills            ports.SkillSet
	Preferences       ports.Preferences
	Resumes           ports.Resume
	ResumeVersions    ports.ResumeVersion
	ResumePreferences ports.ResumePreference
	Cleanup           ports.ResumeCleanup
	Outbox            ports.Outbox
}

func NewRepositories(client *postgres.Client) *Repositories {
	return &Repositories{
		Transactions: txmanager.New[pgx.Tx](client), Reader: queryrepo.NewPostgresReader(client),
		Profiles:          profilerepo.NewPostgresRepository(client),
		Experiences:       experiencerepo.NewPostgresRepository(client),
		Educations:        educationrepo.NewPostgresRepository(client),
		Skills:            skillsetrepo.NewPostgresRepository(client),
		Preferences:       preferencesrepo.NewPostgresRepository(client),
		Resumes:           resumerepo.NewPostgresRepository(client),
		ResumeVersions:    resumeversionrepo.NewPostgresRepository(client),
		ResumePreferences: resumepreferencerepo.NewPostgresRepository(client),
		Cleanup:           resumecleanuprepo.NewPostgresRepository(client),
		Outbox:            outboxrepo.NewPostgresRepository(client),
	}
}
