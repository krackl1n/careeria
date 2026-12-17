package repository_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	invitation "github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func TestInvitationCreate(t *testing.T) {
	for _, tc := range []struct {
		name      string
		duplicate bool
		owner     bool
		want      error
	}{
		{name: "pending"}, {name: "one pending per recipient", duplicate: true, want: repository.ErrAlreadyExists},
		{name: "cannot grant owner", owner: true, want: repository.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			entity, err := invitation.New(uuid.New(), c, uuid.New(), d.actor, role.Recruiter, d.now.Add(time.Hour), d.now)
			if err != nil {
				t.Fatal(err)
			}
			if tc.duplicate {
				if err := d.invitations.Create(t.Context(), entity, uuid.New(), "hash"); err != nil {
					t.Fatal(err)
				}
				entity.ID = uuid.New()
			}
			if tc.owner {
				entity.ProposedRole = role.Owner
			}
			request := uuid.New()
			err = d.invitations.Create(t.Context(), entity, request, "hash")
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.want != nil {
				return
			}
			got, err := d.invitations.GetPendingByIdentity(t.Context(), c.ID, entity.InviteeIdentityID)
			if err != nil || !reflect.DeepEqual(got, entity) {
				t.Fatalf("roundtrip: %+v %v", got, err)
			}
			id, hash, err := d.receipts.GetInvitation(t.Context(), request)
			if err != nil || id != entity.ID || hash != "hash" {
				t.Fatalf("receipt: %v %q %v", id, hash, err)
			}
		})
	}
}

func TestInvitationUpdate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		accept bool
		stale  bool
		tamper bool
		want   error
	}{
		{name: "accepted", accept: true}, {name: "revoked"},
		{name: "stale", stale: true, want: domain.ErrVersionConflict},
		{name: "immutable proposed role", tamper: true, want: domain.ErrVersionConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			entity, err := invitation.New(uuid.New(), c, uuid.New(), d.actor, role.Admin, d.now.Add(time.Hour), d.now)
			if err != nil {
				t.Fatal(err)
			}
			if err := d.invitations.Create(t.Context(), entity, uuid.New(), "hash"); err != nil {
				t.Fatal(err)
			}
			if tc.accept {
				err = entity.Accept(entity.InviteeIdentityID, c, d.now)
			} else {
				err = entity.Revoke(d.now)
			}
			if err != nil {
				t.Fatal(err)
			}
			if tc.tamper {
				entity.ProposedRole = role.HiringManager
			}
			if tc.stale {
				if err := d.invitations.Update(t.Context(), entity, 1); err != nil {
					t.Fatal(err)
				}
			}
			err = d.invitations.Update(t.Context(), entity, 1)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.want == nil {
				got, err := d.invitations.GetByID(t.Context(), c.ID, entity.ID)
				if err != nil || !reflect.DeepEqual(got, entity) {
					t.Fatalf("roundtrip: %+v %v", got, err)
				}
				_, err = d.invitations.GetPendingByIdentity(t.Context(), c.ID, entity.InviteeIdentityID)
				if !errors.Is(err, repository.ErrNotFound) {
					t.Fatalf("closed is still pending: %v", err)
				}
			}
		})
	}
}

func TestInvitationList(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status invitation.Status
		want   int
	}{
		{name: "pending only", status: invitation.Pending, want: 4},
		{name: "revoked only", status: invitation.Revoked, want: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			for i := range 5 {
				entity, err := invitation.New(uuid.New(), c, uuid.New(), d.actor, role.Admin, d.now.Add(time.Hour), d.now)
				if err != nil {
					t.Fatal(err)
				}
				if err := d.invitations.Create(t.Context(), entity, uuid.New(), "hash"); err != nil {
					t.Fatal(err)
				}
				if i == 0 {
					if err := entity.Revoke(d.now); err != nil {
						t.Fatal(err)
					}
					if err := d.invitations.Update(t.Context(), entity, 1); err != nil {
						t.Fatal(err)
					}
				}
			}
			seen := map[uuid.UUID]bool{}
			var cursor *readmodel.Cursor
			for {
				page, err := d.invitations.List(t.Context(), c.ID, []invitation.Status{tc.status}, 2, cursor)
				if err != nil {
					t.Fatal(err)
				}
				for _, entity := range page.Invitations {
					if seen[entity.ID] || entity.Status != tc.status {
						t.Fatalf("duplicate or wrong status: %+v", entity)
					}
					seen[entity.ID] = true
				}
				if page.Next == nil {
					break
				}
				cursor = page.Next
			}
			if len(seen) != tc.want {
				t.Fatalf("count=%d, want %d", len(seen), tc.want)
			}
		})
	}
}

func TestInvitationListExpired(t *testing.T) {
	for _, tc := range []struct {
		name  string
		after time.Duration
		want  int
	}{
		{name: "deadline inclusive", after: time.Hour, want: 3},
		{name: "not yet expired", after: time.Minute, want: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			for i := range 4 {
				expires := d.now.Add(time.Hour)
				if i == 3 {
					expires = expires.Add(time.Hour)
				}
				entity, err := invitation.New(uuid.New(), c, uuid.New(), d.actor, role.Admin, expires, d.now)
				if err != nil {
					t.Fatal(err)
				}
				if err := d.invitations.Create(t.Context(), entity, uuid.New(), "hash"); err != nil {
					t.Fatal(err)
				}
			}
			var cursor *readmodel.Cursor
			seen := map[uuid.UUID]bool{}
			for {
				page, err := d.invitations.ListExpired(t.Context(), d.now.Add(tc.after), 2, cursor)
				if err != nil {
					t.Fatal(err)
				}
				for _, entity := range page.Invitations {
					if seen[entity.ID] {
						t.Fatalf("duplicate %s", entity.ID)
					}
					if entity.Status != invitation.Pending {
						t.Fatalf("listing changed state: %s", entity.Status)
					}
					seen[entity.ID] = true
				}
				if page.Next == nil {
					break
				}
				cursor = page.Next
			}
			if len(seen) != tc.want {
				t.Fatalf("count=%d, want %d", len(seen), tc.want)
			}
		})
	}
}
