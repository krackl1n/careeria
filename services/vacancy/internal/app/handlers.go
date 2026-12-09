package app

import vacancyhandler "github.com/krackl1n/careeria/services/vacancy/internal/transport/grpc/vacancy"

func (a *App) authorizedVacancy() (*vacancyhandler.AuthorizedService, error) {
	if a.authorized != nil {
		return a.authorized, nil
	}

	commands, err := a.Vacancy()
	if err != nil {
		return nil, err
	}

	queries, err := a.VacancyQuery()
	if err != nil {
		return nil, err
	}

	service, err := vacancyhandler.NewAuthorizedService(commands, queries, a.authorization)
	if err != nil {
		return nil, err
	}

	a.authorized = service
	return service, nil
}

func (a *App) VacancyHandler() (*vacancyhandler.Handler, error) {
	if a.handler != nil {
		return a.handler, nil
	}

	service, err := a.authorizedVacancy()
	if err != nil {
		return nil, err
	}

	handler, err := vacancyhandler.NewHandler(service)
	if err != nil {
		return nil, err
	}

	a.handler = handler
	return handler, nil
}

func (a *App) VacancyQueryHandler() (*vacancyhandler.QueryHandler, error) {
	if a.queryHandler != nil {
		return a.queryHandler, nil
	}

	service, err := a.authorizedVacancy()
	if err != nil {
		return nil, err
	}

	handler, err := vacancyhandler.NewQueryHandler(service)
	if err != nil {
		return nil, err
	}

	a.queryHandler = handler
	return handler, nil
}
