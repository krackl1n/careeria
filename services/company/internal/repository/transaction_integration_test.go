package repository_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	company "github.com/krackl1n/careeria/services/company/internal/domain/company"
	invitation "github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	member "github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	verification "github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func TestTransactionAtomicCreation(t *testing.T) {
	rollback := errors.New("rollback requested")
	for _, tc := range []struct {
		name     string
		rollback bool
	}{
		{name: "commit"}, {name: "rollback all records", rollback: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c, err := company.New(uuid.New(), company.Profile{Name: "Atomic"}, d.now)
			if err != nil {
				t.Fatal(err)
			}
			owner, err := member.New(uuid.New(), c.ID, d.actor, role.Owner, d.now)
			if err != nil {
				t.Fatal(err)
			}
			request := uuid.New()
			err = d.tx.Do(t.Context(), func(ctx context.Context) error {
				if err := d.companies.Create(ctx, c, request, "hash"); err != nil {
					return err
				}
				return d.tx.Do(ctx, func(ctx context.Context) error {
					if err := d.members.Create(ctx, owner); err != nil {
						return err
					}
					if err := d.audit.Create(ctx, uuid.New(), c.ID, d.actor, owner.ID, "CompanyCreated", "", d.now); err != nil {
						return err
					}
					if err := d.outbox.Create(
						ctx,
						uuid.New(),
						uuid.New(),
						c.ID,
						"Company",
						"CompanyCreated",
						1,
						[]byte(`{"company_id":"`+c.ID.String()+`"}`),
						d.now,
					); err != nil {
						return err
					}
					if tc.rollback {
						return rollback
					}
					return nil
				})
			})
			var want error
			if tc.rollback {
				want = rollback
			}
			if !errors.Is(err, want) {
				t.Fatalf("got %v, want %v", err, want)
			}
			for _, table := range []string{"companies", "company_members", "company_audit_events", "outbox_messages"} {
				var count int
				if err := d.client.Executor(t.Context()).QueryRow(t.Context(), "SELECT count(*) FROM public."+table).Scan(&count); err != nil {
					t.Fatal(err)
				}
				expected := 1
				if tc.rollback {
					expected = 0
				}
				if count != expected {
					t.Errorf("%s count=%d, want %d", table, count, expected)
				}
			}
			_, _, err = d.receipts.GetCompany(t.Context(), request)
			if tc.rollback && !errors.Is(err, repository.ErrNotFound) {
				t.Fatalf("creation receipt survived rollback: %v", err)
			}
		})
	}
}

func TestRepositoryLock(t *testing.T) {
	for _, resource := range []string{"company", "member", "invitation", "verification"} {
		t.Run(resource, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			m := d.member(t, c, role.Owner)
			inv, err := invitation.New(uuid.New(), c, uuid.New(), d.actor, role.Admin, d.now.AddDate(0, 0, 1), d.now)
			if err != nil {
				t.Fatal(err)
			}
			if err := d.invitations.Create(t.Context(), inv, uuid.New(), "hash"); err != nil {
				t.Fatal(err)
			}
			v, err := verification.New(uuid.New(), d.actor, c, 1, d.now)
			if err != nil {
				t.Fatal(err)
			}
			if err := d.verifications.Create(t.Context(), v, uuid.New(), "hash"); err != nil {
				t.Fatal(err)
			}
			lock := func(ctx context.Context) error {
				var err error
				switch resource {
				case "company":
					_, err = d.companies.Lock(ctx, c.ID)
				case "member":
					_, err = d.members.Lock(ctx, c.ID, m.ID)
				case "invitation":
					_, err = d.invitations.Lock(ctx, c.ID, inv.ID)
				case "verification":
					_, err = d.verifications.Lock(ctx, c.ID, v.ID)
				}
				return err
			}
			if err := lock(t.Context()); !errors.Is(err, repository.ErrTransactionRequired) {
				t.Fatalf("lock outside tx: %v", err)
			}
			if err := d.tx.Do(t.Context(), lock); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestConcurrentOwnerChanges(t *testing.T) {
	for _, tc := range []struct {
		name  string
		retry bool
	}{
		{name: "one shared company version wins"}, {name: "retry protects final owner", retry: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			owners := []*member.Member{d.member(t, c, role.Owner), d.member(t, c, role.Owner)}
			start := make(chan struct{})
			type result struct {
				index int
				err   error
			}
			results := make(chan result, 2)
			change := func(index int, expected int64) error {
				return d.tx.Do(t.Context(), func(ctx context.Context) error {
					if _, err := d.companies.AdvanceVersion(ctx, c.ID, expected, d.now); err != nil {
						return err
					}
					target, err := d.members.Lock(ctx, c.ID, owners[index].ID)
					if err != nil {
						return err
					}
					count, err := d.members.CountActiveOwners(ctx, c.ID)
					if err != nil {
						return err
					}
					if err := target.Suspend(count, d.now); err != nil {
						return err
					}
					return d.members.Update(ctx, target, target.Version-1)
				})
			}
			for index := range owners {
				go func() { <-start; results <- result{index: index, err: change(index, 1)} }()
			}
			close(start)
			failures := 0
			loser := -1
			for range 2 {
				got := <-results
				if got.err != nil {
					if !errors.Is(got.err, domain.ErrVersionConflict) {
						t.Fatalf("unexpected concurrent error: %v", got.err)
					}
					failures++
					loser = got.index
				}
			}
			if failures != 1 {
				t.Fatalf("conflicts=%d, want 1", failures)
			}
			if tc.retry {
				if err := change(loser, 2); !errors.Is(err, domain.ErrLastOwner) {
					t.Fatalf("retry: %v", err)
				}
			}
			count, err := d.members.CountActiveOwners(t.Context(), c.ID)
			if err != nil || count != 1 {
				t.Fatalf("active owners=%d, error %v", count, err)
			}
			got, err := d.companies.GetByID(t.Context(), c.ID)
			if err != nil || got.Version != 2 {
				t.Fatalf("guard was not rolled back: %+v %v", got, err)
			}
		})
	}
}
