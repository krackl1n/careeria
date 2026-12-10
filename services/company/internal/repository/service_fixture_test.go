package repository_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	companydomain "github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/domain/registration"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/integrations/events"
	"github.com/krackl1n/careeria/services/company/internal/integrations/requesthash"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
	companycase "github.com/krackl1n/careeria/services/company/internal/usecase/company"
	"github.com/krackl1n/careeria/services/company/internal/usecase/invitationexpiry"
	"github.com/krackl1n/careeria/services/company/internal/usecase/membership"
	"github.com/krackl1n/careeria/txmanager"
)

type serviceClock struct{ now time.Time }

func (c *serviceClock) Now() time.Time { return c.now }

type serviceIDs struct{}

func (serviceIDs) New() uuid.UUID { return uuid.New() }

type serviceAuthorization struct {
	db            *database
	t             *testing.T
	denied        error
	identityError error
	beforeReturn  func(access.Action)
	calls         atomic.Int64
}

func (a *serviceAuthorization) Authorize(ctx context.Context, actorID, companyID uuid.UUID, action access.Action) (access.Grant, error) {
	a.calls.Add(1)
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); ok {
		a.t.Error("authorization called inside transaction")
	}

	if a.denied != nil {
		return access.Grant{}, a.denied
	}
	switch action {
	case access.CreateCompany, access.BlockCompany, access.UnblockCompany, access.DecideVerification, access.ExpireInvitations:
		return access.Grant{Scope: access.Platform}, nil
	}
	entity, err := a.db.members.GetByIdentity(ctx, companyID, actorID)
	if err != nil {
		return access.Grant{}, domain.ErrForbidden
	}
	grant := access.Grant{Scope: access.Membership, Role: entity.Role}
	if a.beforeReturn != nil {
		a.beforeReturn(action)
	}

	return grant, nil
}

type services struct {
	db            *database
	companies     *companycase.Service
	membership    *membership.Service
	expiry        *invitationexpiry.Service
	clock         *serviceClock
	authorization *serviceAuthorization
}

func newServices(t *testing.T) *services {
	t.Helper()
	d := newDatabase(t)
	clock := &serviceClock{now: d.now}
	auth := &serviceAuthorization{db: d, t: t}
	encoder := events.Encoder{}
	hasher := requesthash.Hasher{}
	ids := serviceIDs{}
	company, err := companycase.NewService(
		d.companies,
		d.members,
		d.verifications,
		d.receipts,
		d.view,
		d.audit,
		d.outbox,
		d.tx,
		auth,
		clock,
		ids,
		encoder,
		hasher,
	)
	if err != nil {
		t.Fatal(err)
	}
	membership, err := membership.NewService(
		d.companies,
		d.members,
		d.invitations,
		d.receipts,
		d.audit,
		d.outbox,
		d.tx,
		auth,
		auth,
		clock,
		ids,
		encoder,
		hasher,
	)
	if err != nil {
		t.Fatal(err)
	}
	expiry, err := invitationexpiry.NewService(d.companies, d.invitations, d.audit, d.outbox, d.tx, auth, clock, ids, encoder)
	if err != nil {
		t.Fatal(err)
	}

	return &services{
		db:            d,
		companies:     company,
		membership:    membership,
		expiry:        expiry,
		clock:         clock,
		authorization: auth,
	}
}

func (s *services) create(t *testing.T) (readmodel.Company, *member.Member) {
	t.Helper()
	c, m, err := s.companies.CreateCompany(t.Context(), s.db.actor, uuid.New(), companydomain.Profile{
		Name: "Acme", Registration: registration.Details{LegalName: "Acme LLC", Country: "US", Number: "123"},
	})
	if err != nil {
		t.Fatal(err)
	}

	return c, m
}

func (s *services) companyVersion(t *testing.T, id uuid.UUID) int64 {
	t.Helper()
	c, err := s.db.companies.GetByID(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return c.Version
}

func requireKind(t *testing.T, err error, want apperr.Kind) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatal(err)
		}
		return
	}

	var app *apperr.Error
	if !errors.As(err, &app) || app.Category() != string(want) {
		t.Fatalf("error=%v, want kind %s", err, want)
	}
}

func countRows(t *testing.T, d *database, table string) int {
	t.Helper()
	var n int
	if err := d.client.Executor(t.Context()).QueryRow(t.Context(), "SELECT count(*) FROM public."+pgx.Identifier{table}.Sanitize()).Scan(&n); err != nil {
		t.Fatal(err)
	}

	return n
}

func addOwner(t *testing.T, s *services, companyID uuid.UUID) *member.Member {
	t.Helper()
	m, err := member.New(uuid.New(), companyID, uuid.New(), role.Owner, s.clock.now)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.db.members.Create(t.Context(), m); err != nil {
		t.Fatal(err)
	}

	return m
}

func (a *serviceAuthorization) RequireIdentity(ctx context.Context, id uuid.UUID) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); ok {
		a.t.Error("identity lookup called inside transaction")
	}

	return a.identityError
}
