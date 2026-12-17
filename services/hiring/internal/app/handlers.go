package app

import (
	"fmt"

	applicationhandler "github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/application"
	interviewhandler "github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/interview"
	offerhandler "github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/offer"
)

func (a *App) ApplicationHandler() (*applicationhandler.Handler, error) {
	if a.applicationHandler != nil {
		return a.applicationHandler, nil
	}
	service, err := a.ApplicationService()
	if err != nil {
		return nil, err
	}
	handler, err := applicationhandler.NewHandler(service)
	if err != nil {
		return nil, fmt.Errorf("initialize application handler: %w", err)
	}
	a.applicationHandler = handler
	return handler, nil
}

func (a *App) InterviewHandler() (*interviewhandler.Handler, error) {
	if a.interviewHandler != nil {
		return a.interviewHandler, nil
	}
	service, err := a.InterviewService()
	if err != nil {
		return nil, err
	}
	handler, err := interviewhandler.NewHandler(service)
	if err != nil {
		return nil, fmt.Errorf("initialize interview handler: %w", err)
	}
	a.interviewHandler = handler
	return handler, nil
}

func (a *App) OfferHandler() (*offerhandler.Handler, error) {
	if a.offerHandler != nil {
		return a.offerHandler, nil
	}
	service, err := a.OfferService()
	if err != nil {
		return nil, err
	}
	handler, err := offerhandler.NewHandler(service)
	if err != nil {
		return nil, fmt.Errorf("initialize offer handler: %w", err)
	}
	a.offerHandler = handler
	return handler, nil
}
