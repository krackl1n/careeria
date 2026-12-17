package repository_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/integrations/events"
	auditr "github.com/krackl1n/careeria/services/company/internal/repository/audit"
	companyr "github.com/krackl1n/careeria/services/company/internal/repository/company"
	invitationr "github.com/krackl1n/careeria/services/company/internal/repository/invitation"
	outboxr "github.com/krackl1n/careeria/services/company/internal/repository/outbox"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
	"github.com/krackl1n/careeria/services/company/internal/usecase/invitationexpiry"
)

type queryCounter struct {
	client *postgres.Client
	count  int
}

func (p *queryCounter) Executor(ctx context.Context) postgres.Executor {
	return &countedExecutor{Executor: p.client.Executor(ctx), counter: p}
}

type countedExecutor struct {
	postgres.Executor
	counter *queryCounter
}

func (e *countedExecutor) Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	e.counter.count++
	return e.Executor.Exec(ctx, query, args...)
}

func (e *countedExecutor) Query(ctx context.Context, query string, args ...any) (pgx.Rows, error) {
	e.counter.count++
	return e.Executor.Query(ctx, query, args...)
}

func (e *countedExecutor) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	e.counter.count++
	return e.Executor.QueryRow(ctx, query, args...)
}

func TestServiceExpireInvitations(t *testing.T) {
	for _, tc := range []struct {
		name           string
		limit          int
		beforeDeadline bool
		brokenEvents   bool
		blocked        bool
		want           int
		kind           apperr.Kind
	}{
		{name: "bounded batch", limit: 3, want: 3},
		{name: "many invitations use six database queries", limit: 20, want: 8},
		{name: "deadline not reached", limit: 20, beforeDeadline: true},
		{name: "blocked companies still expire invitations", limit: 20, blocked: true, want: 8},
		{
			name:         "outbox failure rolls back every aggregate",
			limit:        20,
			brokenEvents: true,
			kind:         apperr.Unavailable,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			for range 8 {
				inv, err := invitation.New(uuid.New(), c, uuid.New(), s.db.actor, role.Admin, s.clock.now.Add(time.Hour), s.clock.now)
				if err != nil {
					t.Fatal(err)
				}
				if err := s.db.invitations.Create(t.Context(), inv, uuid.New(), "hash"); err != nil {
					t.Fatal(err)
				}
			}
			version := int64(1)
			if tc.blocked {
				got, err := s.companies.BlockCompany(t.Context(), uuid.New(), c.ID, version, "review")
				requireKind(t, err, "")
				version = got.Company.Version
			}
			if !tc.beforeDeadline {
				s.clock.now = s.clock.now.Add(time.Hour)
			}
			counter := &queryCounter{client: s.db.client}
			var encoder invitationexpiry.EventEncoder = events.Encoder{}
			if tc.brokenEvents {
				encoder = malformedEventEncoder{}
			}
			worker, err := invitationexpiry.NewService(
				companyr.NewPostgresRepository(counter),
				invitationr.NewPostgresRepository(counter),
				auditr.NewPostgresRepository(counter),
				outboxr.NewPostgresRepository(counter),
				s.db.tx,
				s.authorization,
				s.clock,
				serviceIDs{},
				encoder,
			)
			requireKind(t, err, "")
			beforeEvents := countRows(t, s.db, "outbox_messages")
			got, err := worker.ExpireInvitations(t.Context(), uuid.New(), tc.limit)
			requireKind(t, err, tc.kind)
			if got != tc.want {
				t.Fatalf("expired %d, want %d", got, tc.want)
			}
			if !tc.beforeDeadline && counter.count != 6 {
				t.Fatalf("SQL query count=%d, want 6", counter.count)
			}
			page, err := s.db.invitations.List(t.Context(), c.ID, []invitation.Status{invitation.Expired}, 100, nil)
			if err != nil || len(page.Invitations) != tc.want {
				t.Fatalf("expired rows=%d, error %v", len(page.Invitations), err)
			}
			wantVersion := version
			if tc.want > 0 {
				wantVersion++
			}
			if s.companyVersion(t, c.ID) != wantVersion {
				t.Fatal("wrong company guard after expiry")
			}
			if countRows(t, s.db, "outbox_messages") != beforeEvents+tc.want {
				t.Fatal("wrong expiry event count")
			}
		})
	}
}

func TestServiceExpireInvitationsAcrossCompanies(t *testing.T) {
	for _, limit := range []int{2, 4} {
		t.Run(fmt.Sprintf("batch_%d", limit), func(t *testing.T) {
			s := newServices(t)
			companyIDs := make([]uuid.UUID, 0, 2)
			for range 2 {
				created, _ := s.create(t)
				c := created.Company
				companyIDs = append(companyIDs, c.ID)
				for range 3 {
					inv, err := invitation.New(uuid.New(), c, uuid.New(), s.db.actor, role.Admin, s.clock.now.Add(time.Hour), s.clock.now)
					if err != nil {
						t.Fatal(err)
					}
					if err := s.db.invitations.Create(t.Context(), inv, uuid.New(), "hash"); err != nil {
						t.Fatal(err)
					}
				}
			}
			s.clock.now = s.clock.now.Add(time.Hour)
			got, err := s.expiry.ExpireInvitations(t.Context(), uuid.New(), limit)
			requireKind(t, err, "")
			if got != limit {
				t.Fatalf("expired %d, want %d", got, limit)
			}
			total := 0
			for _, companyID := range companyIDs {
				page, err := s.db.invitations.List(t.Context(), companyID, []invitation.Status{invitation.Expired}, 10, nil)
				if err != nil {
					t.Fatal(err)
				}
				total += len(page.Invitations)
				expectedVersion := int64(1)
				if len(page.Invitations) > 0 {
					expectedVersion = 2
				}
				if s.companyVersion(t, companyID) != expectedVersion {
					t.Fatal("wrong company guard for partially touched batch")
				}
			}
			if total != limit {
				t.Fatalf("stored %d expired invitations, want %d", total, limit)
			}
		})
	}
}
