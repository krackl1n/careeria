package app

import (
	business "github.com/krackl1n/careeria/services/api-gateway/internal/integrations/business"
)

func (a *App) BusinessIntegration() (*business.Clients, error) {
	if a.businessIntegration != nil {
		return a.businessIntegration, nil
	}
	cfg := a.dependencies.Config.Business
	if !cfg.Enabled {
		a.businessIntegration = business.New(business.Connections{})
		return a.businessIntegration, nil
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	dialer, err := a.IntegrationGRPCDialer()
	if err != nil {
		return nil, err
	}
	connections := business.Connections{}
	if conn, err := dialer.Dial(cfg.Candidate, "candidate"); err != nil {
		return nil, err
	} else {
		a.dependencies.Closer.Add(conn)
		connections.Candidate = conn
	}
	if conn, err := dialer.Dial(cfg.Company, "company"); err != nil {
		return nil, err
	} else {
		a.dependencies.Closer.Add(conn)
		connections.Company = conn
	}
	if conn, err := dialer.Dial(cfg.Vacancy, "vacancy"); err != nil {
		return nil, err
	} else {
		a.dependencies.Closer.Add(conn)
		connections.Vacancy = conn
	}
	if conn, err := dialer.Dial(cfg.Hiring, "hiring"); err != nil {
		return nil, err
	} else {
		a.dependencies.Closer.Add(conn)
		connections.Hiring = conn
	}
	if conn, err := dialer.Dial(cfg.Notification, "notification"); err != nil {
		return nil, err
	} else {
		a.dependencies.Closer.Add(conn)
		connections.Notification = conn
	}
	if conn, err := dialer.Dial(cfg.File, "file"); err != nil {
		return nil, err
	} else {
		a.dependencies.Closer.Add(conn)
		connections.File = conn
	}
	if conn, err := dialer.Dial(cfg.Communication, "communication"); err != nil {
		return nil, err
	} else {
		a.dependencies.Closer.Add(conn)
		connections.Communication = conn
	}
	if conn, err := dialer.Dial(cfg.Assessment, "assessment"); err != nil {
		return nil, err
	} else {
		a.dependencies.Closer.Add(conn)
		connections.Assessment = conn
	}
	a.businessIntegration = business.New(connections)
	return a.businessIntegration, nil
}
