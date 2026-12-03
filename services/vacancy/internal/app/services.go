package app

import (
	commands "github.com/krackl1n/careeria/services/vacancy/internal/usecase/vacancy"
	queries "github.com/krackl1n/careeria/services/vacancy/internal/usecase/vacancyquery"
)

func (a *App) Vacancy() (*commands.Service, error) {
	if a.vacancy != nil {
		return a.vacancy, nil
	}

	service, err := commands.NewService(a.Vacancies(), a.Outbox(), a.Transactions(), a.clock, a.ids)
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
