package app

import (
	applicationcase "github.com/krackl1n/careeria/services/hiring/internal/usecase/application"
	interviewcase "github.com/krackl1n/careeria/services/hiring/internal/usecase/interview"
	offercase "github.com/krackl1n/careeria/services/hiring/internal/usecase/offer"
)

type Option func(*App)

func WithApplicationAuthorizer(authorizer applicationcase.Authorizer) Option {
	return func(a *App) { a.applicationAuthorizer = authorizer }
}

func WithInterviewAuthorizer(authorizer interviewcase.Authorizer) Option {
	return func(a *App) { a.interviewAuthorizer = authorizer }
}

func WithOfferAuthorizer(authorizer offercase.Authorizer) Option {
	return func(a *App) { a.offerAuthorizer = authorizer }
}

func WithMeetingRooms(rooms interviewcase.MeetingRooms) Option {
	return func(a *App) { a.meetingRooms = rooms }
}
