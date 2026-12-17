package app

import (
	companypb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	companyadapter "github.com/krackl1n/careeria/services/vacancy/internal/integrations/company"
	"github.com/krackl1n/careeria/services/vacancy/internal/integrations/events"
	"github.com/krackl1n/careeria/services/vacancy/internal/integrations/fingerprint"
	"github.com/krackl1n/careeria/services/vacancy/internal/service/creation"
	commands "github.com/krackl1n/careeria/services/vacancy/internal/usecase/vacancy"
	queries "github.com/krackl1n/careeria/services/vacancy/internal/usecase/vacancyquery"
)

func (a *App) Vacancy() (*commands.Service, error) {
	if a.vacancy != nil {
		return a.vacancy, nil
	}

	service, err := commands.NewService(a.Vacancies(), &events.Recorder{
		IDs:    a.ids,
		Outbox: a.Outbox(),
	}, a.Transactions(), a.clock, a.ids, creation.Reader{
		Index:     a.CreationRequests(),
		Vacancies: a.Vacancies(),
	}, fingerprint.Fingerprints{}, companyadapter.New(companypb.NewCompanyServiceClient(a.dependencies.CompanyConnection)))
	if err != nil {
		return nil, err
	}

	a.vacancy = service
	return service, nil
}

func (a *App) VacancyQuery() (*queries.Service, error) {
	if a.vacancyQuery != nil {
		return a.vacancyQuery, nil
	}

	service, err := queries.NewService(a.Vacancies())
	if err != nil {
		return nil, err
	}

	a.vacancyQuery = service
	return service, nil
}
