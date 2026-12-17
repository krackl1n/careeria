package app

import (
	"github.com/krackl1n/careeria/services/company/internal/integrations/events"
	"github.com/krackl1n/careeria/services/company/internal/integrations/requesthash"
	companycase "github.com/krackl1n/careeria/services/company/internal/usecase/company"
	expirycase "github.com/krackl1n/careeria/services/company/internal/usecase/invitationexpiry"
	membershipcase "github.com/krackl1n/careeria/services/company/internal/usecase/membership"
)

func (a *App) Company() (*companycase.Service, error) {
	if a.company != nil {
		return a.company, nil
	}
	service, err := companycase.NewService(
		a.Companies(),
		a.Members(),
		a.Verifications(),
		a.CreationRequests(),
		a.CompanyView(),
		a.Audit(),
		a.Outbox(),
		a.Transactions(),
		a.authorizer,
		a.clock,
		a.ids,
		events.Encoder{},
		requesthash.Hasher{},
	)
	if err != nil {
		return nil, err
	}
	a.company = service
	return service, nil
}

func (a *App) Membership() (*membershipcase.Service, error) {
	if a.membership != nil {
		return a.membership, nil
	}
	service, err := membershipcase.NewService(
		a.Companies(),
		a.Members(),
		a.Invitations(),
		a.CreationRequests(),
		a.Audit(),
		a.Outbox(),
		a.Transactions(),
		a.authorizer,
		a.identities,
		a.clock,
		a.ids,
		events.Encoder{},
		requesthash.Hasher{},
	)
	if err != nil {
		return nil, err
	}
	a.membership = service
	return service, nil
}

func (a *App) InvitationExpiry() (*expirycase.Service, error) {
	if a.expiry != nil {
		return a.expiry, nil
	}
	service, err := expirycase.NewService(
		a.Companies(),
		a.Invitations(),
		a.Audit(),
		a.Outbox(),
		a.Transactions(),
		a.authorizer,
		a.clock,
		a.ids,
		events.Encoder{},
	)
	if err != nil {
		return nil, err
	}
	a.expiry = service
	return service, nil
}
