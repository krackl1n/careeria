package application

import domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"

func toDomain(m row) *domain.JobApplication {
	return &domain.JobApplication{
		ID:              m.ID,
		VacancySnapshot: domain.VacancySnapshot{VacancyTitle: m.VacancyTitle, CompanyID: m.CompanyID, CompanyName: m.CompanyName}, SubmissionRevision: m.SubmissionRevision,
		ReviewCompanyID: m.ReviewCompanyID, ReviewStatus: m.ReviewStatus, ReviewVacancyTitle: m.ReviewVacancyTitle,
		Submission:   domain.Submission{ResumeID: m.ResumeID, ResumeVersionID: m.ResumeVersionID, ResumeTitle: m.ResumeTitle, CoverLetter: m.CoverLetter},
		VacancyID:    m.VacancyID,
		CandidateID:  m.CandidateID,
		CurrentStage: domain.PipelineStage(m.Stage),
		Version:      m.Version,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}
