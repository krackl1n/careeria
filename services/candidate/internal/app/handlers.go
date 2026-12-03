package app

import (
	profilehandler "github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidateprofile"
	queryhandler "github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidatequery"
	resumehandler "github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/resume"
)

type Handlers struct {
	Profile *profilehandler.Handler
	Query   *queryhandler.Handler
	Resume  *resumehandler.Handler
}

func (a *App) Handlers() (Handlers, error) {
	profiles, err := a.Profile()
	if err != nil {
		return Handlers{}, err
	}

	queries, err := a.Query()
	if err != nil {
		return Handlers{}, err
	}

	resumes, err := a.Resume()
	if err != nil {
		return Handlers{}, err
	}

	profileHandler, err := profilehandler.NewHandler(profiles)
	if err != nil {
		return Handlers{}, err
	}

	queryHandler, err := queryhandler.NewHandler(queries)
	if err != nil {
		return Handlers{}, err
	}

	resumeHandler, err := resumehandler.NewHandler(resumes, queries)
	if err != nil {
		return Handlers{}, err
	}

	return Handlers{
		Profile: profileHandler,
		Query:   queryHandler,
		Resume:  resumeHandler,
	}, nil
}
