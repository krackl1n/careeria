package application

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const selectApplication = `
SELECT id, vacancy_id, candidate_id, current_stage, version, created_at, updated_at,
       COALESCE(resume_id::text,''), COALESCE(resume_version_id::text,''), resume_title, cover_letter,
       COALESCE(review_company_id::text,''), review_status, review_vacancy_title,
       vacancy_title,company_name,COALESCE(company_id::text,''),submission_revision
FROM public.applications`

type row struct {
	VacancyTitle, CompanyName, CompanyID string
	SubmissionRevision                   int64
	ReviewCompanyID                      string
	ReviewStatus                         string
	ReviewVacancyTitle                   string

	ResumeID        string
	ResumeVersionID string
	ResumeTitle     string
	CoverLetter     string
	ID              uuid.UUID
	VacancyID       uuid.UUID
	CandidateID     uuid.UUID
	Stage           string
	Version         int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.VacancyID,
		&m.CandidateID,
		&m.Stage,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.ResumeID, &m.ResumeVersionID, &m.ResumeTitle, &m.CoverLetter, &m.ReviewCompanyID, &m.ReviewStatus, &m.ReviewVacancyTitle, &m.VacancyTitle, &m.CompanyName, &m.CompanyID, &m.SubmissionRevision,
	)
	return m, err
}
