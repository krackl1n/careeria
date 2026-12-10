package repository_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	member "github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func TestMemberCreate(t *testing.T) {
	for _, tc := range []struct {
		name           string
		duplicate      bool
		missingCompany bool
		want           error
	}{
		{name: "membership"}, {name: "duplicate pair", duplicate: true, want: repository.ErrAlreadyExists},
		{name: "unknown company", missingCompany: true, want: repository.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			identity := uuid.New()
			m, err := member.New(uuid.New(), c.ID, identity, role.Owner, d.now)
			if err != nil {
				t.Fatal(err)
			}
			if tc.duplicate {
				if err := d.members.Create(t.Context(), m); err != nil {
					t.Fatal(err)
				}
				m.ID = uuid.New()
			}
			if tc.missingCompany {
				m.CompanyID = uuid.New()
			}
			err = d.members.Create(t.Context(), m)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.want == nil {
				got, err := d.members.GetByIdentity(t.Context(), c.ID, identity)
				if err != nil || !reflect.DeepEqual(got, m) {
					t.Fatalf("roundtrip: %+v %v", got, err)
				}
				if _, err := d.members.GetByID(t.Context(), uuid.New(), m.ID); !errors.Is(err, repository.ErrNotFound) {
					t.Fatalf("cross-company lookup: %v", err)
				}
			}
		})
	}
}

func TestMemberUpdate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tamper bool
		stale  bool
		want   error
	}{
		{name: "changed role"}, {name: "immutable identity", tamper: true, want: domain.ErrVersionConflict},
		{name: "stale version", stale: true, want: domain.ErrVersionConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			m := d.member(t, c, role.Recruiter)
			if err := m.ChangeRole(role.Admin, 0, d.now); err != nil {
				t.Fatal(err)
			}
			if tc.tamper {
				m.IdentityID = uuid.New()
			}
			if tc.stale {
				if err := d.members.Update(t.Context(), m, 1); err != nil {
					t.Fatal(err)
				}
			}
			err := d.members.Update(t.Context(), m, 1)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.want == nil {
				got, err := d.members.GetByID(t.Context(), c.ID, m.ID)
				if err != nil || !reflect.DeepEqual(got, m) {
					t.Fatalf("roundtrip: %+v %v", got, err)
				}
			}
		})
	}
}

func TestMemberList(t *testing.T) {
	for _, tc := range []struct {
		name     string
		limit    int
		statuses []member.Status
		cursor   *readmodel.Cursor
		want     error
	}{
		{name: "keyset with equal timestamps", limit: 2, statuses: []member.Status{member.Active}},
		{name: "suspended excluded", limit: 4, statuses: []member.Status{member.Suspended}},
		{name: "empty filters", limit: 2, want: repository.ErrInvalid},
		{name: "invalid status", limit: 2, statuses: []member.Status{"OTHER"}, want: repository.ErrInvalid},
		{
			name:     "invalid cursor",
			limit:    2,
			statuses: []member.Status{member.Active},
			cursor:   &readmodel.Cursor{},
			want:     repository.ErrInvalid,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			for range 5 {
				d.member(t, c, role.Recruiter)
			}
			other := d.company(t)
			d.member(t, other, role.Recruiter)
			page, err := d.members.List(t.Context(), c.ID, tc.statuses, tc.limit, tc.cursor)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.want != nil {
				return
			}
			seen := map[uuid.UUID]bool{}
			for {
				for _, m := range page.Members {
					if m.CompanyID != c.ID || seen[m.ID] {
						t.Fatalf("wrong scope or duplicate: %s", m.ID)
					}
					seen[m.ID] = true
				}
				if page.Next == nil {
					break
				}
				page, err = d.members.List(t.Context(), c.ID, tc.statuses, tc.limit, page.Next)
				if err != nil {
					t.Fatal(err)
				}
			}
			wantCount := 5
			if tc.statuses[0] == member.Suspended {
				wantCount = 0
			}
			if len(seen) != wantCount {
				t.Fatalf("members=%d want %d", len(seen), wantCount)
			}
		})
	}
}

func TestMemberCountActiveOwners(t *testing.T) {
	for _, tc := range []struct {
		name    string
		suspend bool
		want    int
	}{
		{name: "both active", want: 2}, {name: "suspended excluded", suspend: true, want: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			m := d.member(t, c, role.Owner)
			d.member(t, c, role.Owner)
			d.member(t, c, role.Admin)
			if tc.suspend {
				if err := m.Suspend(2, d.now); err != nil {
					t.Fatal(err)
				}
				if err := d.members.Update(t.Context(), m, 1); err != nil {
					t.Fatal(err)
				}
			}
			if err := d.tx.Do(t.Context(), func(ctx context.Context) error {
				if _, err := d.companies.AdvanceVersion(ctx, c.ID, 1, d.now); err != nil {
					return err
				}
				count, err := d.members.CountActiveOwners(ctx, c.ID)
				if err == nil && count != tc.want {
					t.Errorf("count=%d, want %d", count, tc.want)
				}
				return err
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
