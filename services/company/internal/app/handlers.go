package app

import (
	companyhandler "github.com/krackl1n/careeria/services/company/internal/transport/grpc/company"
	membershiphandler "github.com/krackl1n/careeria/services/company/internal/transport/grpc/membership"
)

func (a *App) CompanyHandler() (*companyhandler.Handler, error) {
	if a.companyHandler != nil {
		return a.companyHandler, nil
	}
	service, err := a.Company()
	if err != nil {
		return nil, err
	}
	handler, err := companyhandler.NewHandler(service)
	if err != nil {
		return nil, err
	}
	a.companyHandler = handler
	return handler, nil
}

func (a *App) MembershipHandler() (*membershiphandler.Handler, error) {
	if a.membershipHandler != nil {
		return a.membershipHandler, nil
	}
	service, err := a.Membership()
	if err != nil {
		return nil, err
	}
	handler, err := membershiphandler.NewHandler(service)
	if err != nil {
		return nil, err
	}
	handler.Names, _ = a.identities.(membershiphandler.NameDirectory)
	a.membershipHandler = handler
	return handler, nil
}
