package repository_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	company "github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/registration"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func TestCompanyCreate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		profile company.Profile
	}{
		{name: "optional fields absent", profile: company.Profile{Name: "Acme"}},
		{
			name: "complete profile",
			profile: company.Profile{
				Name:         "Acme",
				Description:  "Employer",
				WebsiteURL:   "https://example.com",
				Registration: registration.Details{LegalName: "Acme LLC", Country: "US", Number: "123"},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c, err := company.New(uuid.New(), tc.profile, d.now)
			if err != nil {
				t.Fatal(err)
			}
			requestID := uuid.New()
			if err := d.companies.Create(t.Context(), c, requestID, "hash"); err != nil {
				t.Fatal(err)
			}
			got, err := d.companies.GetByID(t.Context(), c.ID)
			if err != nil || !reflect.DeepEqual(got, c) {
				t.Fatalf("got %+v, error %v; want %+v", got, err, c)
			}
			id, hash, err := d.receipts.GetCompany(t.Context(), requestID)
			if err != nil || id != c.ID || hash != "hash" {
				t.Fatalf("receipt: %v %q %v", id, hash, err)
			}
			err = d.companies.Create(t.Context(), c, requestID, "hash")
			if !errors.Is(err, repository.ErrAlreadyExists) {
				t.Fatalf("duplicate error: %v", err)
			}
			var pg *pgconn.PgError
			if errors.As(err, &pg) {
				t.Fatalf("PostgreSQL error escaped: %v", err)
			}
		})
	}
}

func TestCompanyGetByID(t *testing.T) {
	for _, tc := range []struct {
		name     string
		existing bool
		want     error
	}{
		{name: "existing", existing: true}, {name: "missing", want: repository.ErrNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			id := uuid.New()
			if tc.existing {
				id = d.company(t).ID
			}
			_, err := d.companies.GetByID(t.Context(), id)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestCompanyUpdate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*database, *company.Company) error
		stale  bool
		want   error
	}{
		{name: "profile", change: func(d *database, c *company.Company) error {
			p := c.Profile
			p.Description = "new"
			_, err := c.ReviseProfile(p, d.now.Add(time.Second))
			return err
		}},
		{
			name:   "block",
			change: func(d *database, c *company.Company) error { return c.Block(d.actor, "review", d.now.Add(time.Second)) },
		},
		{
			name:   "stale version",
			change: func(d *database, c *company.Company) error { _, err := c.ReviseProfile(c.Profile, d.now); return err },
			stale:  true,
			want:   domain.ErrVersionConflict,
		},
		{name: "immutable creation time", change: func(d *database, c *company.Company) error {
			c.CreatedAt = c.CreatedAt.Add(time.Microsecond)
			c.Version++
			return nil
		}, want: domain.ErrVersionConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			if err := tc.change(d, c); err != nil {
				t.Fatal(err)
			}
			if tc.stale {
				if err := d.companies.Update(t.Context(), c, 1); err != nil {
					t.Fatal(err)
				}
			}
			err := d.companies.Update(t.Context(), c, 1)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.want == nil {
				got, err := d.companies.GetByID(t.Context(), c.ID)
				if err != nil || !reflect.DeepEqual(got, c) {
					t.Fatalf("roundtrip mismatch: %+v %v", got, err)
				}
			}
		})
	}
}

func TestCompanyAdvanceVersion(t *testing.T) {
	for _, tc := range []struct {
		name        string
		transaction bool
		expected    int64
		offset      time.Duration
		want        error
	}{
		{name: "guard", transaction: true, expected: 1},
		{name: "stale", transaction: true, expected: 2, want: domain.ErrVersionConflict},
		{
			name:        "earlier time",
			transaction: true,
			expected:    1,
			offset:      -time.Second,
			want:        domain.ErrVersionConflict,
		},
		{name: "requires manager", expected: 1, want: repository.ErrTransactionRequired},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			run := func(ctx context.Context) error {
				_, err := d.companies.AdvanceVersion(ctx, c.ID, tc.expected, d.now.Add(tc.offset))
				return err
			}
			var err error
			if tc.transaction {
				err = d.tx.Do(t.Context(), run)
			} else {
				err = run(t.Context())
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			got, err := d.companies.GetByID(t.Context(), c.ID)
			if err != nil {
				t.Fatal(err)
			}
			wantVersion := int64(1)
			if tc.want == nil {
				wantVersion = 2
			}
			if got.Version != wantVersion {
				t.Fatalf("version=%d, want %d", got.Version, wantVersion)
			}
		})
	}
}
