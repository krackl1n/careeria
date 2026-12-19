package app

import (
	"fmt"
	candidatepb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	companypb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	vacancypb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/integrations/eligibility"

	"github.com/krackl1n/careeria/services/hiring/internal/domain/policy"
	"github.com/krackl1n/careeria/services/hiring/internal/integrations/events"
	"github.com/krackl1n/careeria/services/hiring/internal/integrations/meeting"
	applicationcase "github.com/krackl1n/careeria/services/hiring/internal/usecase/application"
	interviewcase "github.com/krackl1n/careeria/services/hiring/internal/usecase/interview"
	offercase "github.com/krackl1n/careeria/services/hiring/internal/usecase/offer"
)

func (a *App) ApplicationService() (*applicationcase.Service, error) {
	if a.applicationService != nil {
		return a.applicationService, nil
	}
	service, err := applicationcase.NewService(
		a.Applications(),
		a.Interviews(),
		a.Outbox(),
		a.applicationAuthorizer,
		policy.NewOfferEligibilityPolicy(),
		a.Transactions(),
		events.NewFactory(a.idGenerator),
		a.clock,
		a.idGenerator,
		eligibility.New(candidatepb.NewCandidateQueryServiceClient(a.dependencies.CandidateConnection), vacancypb.NewVacancyQueryServiceClient(a.dependencies.VacancyConnection)),
	)
	if err != nil {
		return nil, fmt.Errorf("initialize application service: %w", err)
	}
	service.ConfigureReviews(a.Applications(), eligibility.Relationships{
		Memberships:  companypb.NewMembershipServiceClient(a.dependencies.CompanyConnection),
		Client:       eligibility.New(candidatepb.NewCandidateQueryServiceClient(a.dependencies.CandidateConnection), vacancypb.NewVacancyQueryServiceClient(a.dependencies.VacancyConnection)),
		Applications: a.Applications(),
	})
	a.applicationService = service
	return service, nil
}

func (a *App) InterviewService() (*interviewcase.Service, error) {
	if a.interviewService != nil {
		return a.interviewService, nil
	}
	if a.meetingRooms == nil {
		livekit, err := meeting.NewLiveKitClient(a.dependencies.Config.LiveKit)
		if err != nil {
			return nil, err
		}
		a.meetingRooms = meeting.Client{Registry: meeting.NewRoomStrategy(meeting.NewOnsiteStrategy(""), meeting.NewLiveKitStrategy(livekit))}
	}
	service, err := interviewcase.NewService(
		a.Interviews(),
		a.Applications(),
		a.meetingRooms,
		a.Outbox(),
		a.interviewAuthorizer,
		a.Transactions(),
		events.NewFactory(a.idGenerator),
		a.clock,
		a.idGenerator,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize interview service: %w", err)
	}
	a.interviewService = service
	return service, nil
}

func (a *App) OfferService() (*offercase.Service, error) {
	if a.offerService != nil {
		return a.offerService, nil
	}
	service, err := offercase.NewService(
		a.Offers(),
		a.Applications(),
		a.Outbox(),
		a.offerAuthorizer,
		a.Transactions(),
		events.NewFactory(a.idGenerator),
		a.clock,
		a.idGenerator,
		a.Interviews(),
		policy.NewOfferEligibilityPolicy(),
	)
	if err != nil {
		return nil, fmt.Errorf("initialize offer service: %w", err)
	}
	a.offerService = service
	return service, nil
}
