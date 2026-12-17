package hiring

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	hiringpb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	vacancypb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/rpcclient"
)

type Applications struct {
	Hiring    hiringpb.ApplicationServiceClient
	Vacancies vacancypb.VacancyQueryServiceClient
}

func (a Applications) RequireCandidate(ctx context.Context, companyID, applicationID, candidateID uuid.UUID) error {
	result, err := a.Hiring.GetApplication(ctx, &hiringpb.GetApplicationRequest{ApplicationId: applicationID.String()})
	if err != nil {
		return rpcclient.Error("read hiring application", err)
	}
	application := result.GetApplication()
	if application.GetId() != applicationID.String() || application.GetCandidateId() != candidateID.String() {
		return fmt.Errorf("application candidate: %w", domain.ErrScope)
	}

	vacancy, err := a.Vacancies.GetVacancyByID(ctx, &vacancypb.GetVacancyByIDRequest{
		VacancyId: application.VacancyId, View: vacancypb.VacancyView_VACANCY_VIEW_COMPANY,
	})
	if err != nil {
		return rpcclient.Error("verify application vacancy", err)
	}
	card := vacancy.GetVacancy().GetCompanyVacancy().GetCard()
	if card.GetVacancyId() != application.VacancyId || card.GetCompanyId() != companyID.String() {
		return fmt.Errorf("application company: %w", domain.ErrScope)
	}
	return nil
}
