package repository_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	verification "github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func TestVerificationCreate(t *testing.T) {
	for _, tc := range []struct {
		name      string
		duplicate bool
		want      error
	}{
		{name: "submitted details"}, {name: "one pending per company", duplicate: true, want: repository.ErrAlreadyExists},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			entity, err := verification.New(uuid.New(), d.actor, c, 1, d.now)
			if err != nil {
				t.Fatal(err)
			}
			if tc.duplicate {
				if err := d.verifications.Create(t.Context(), entity, uuid.New(), "hash"); err != nil {
					t.Fatal(err)
				}
				entity.ID = uuid.New()
				entity.Ordinal = 2
			}
			request := uuid.New()
			err = d.verifications.Create(t.Context(), entity, request, "hash")
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.want != nil {
				return
			}
			got, err := d.verifications.GetLatest(t.Context(), c.ID)
			if err != nil || !reflect.DeepEqual(got, entity) {
				t.Fatalf("roundtrip: %+v %v", got, err)
			}
			id, hash, err := d.receipts.GetVerification(t.Context(), request)
			if err != nil || id != entity.ID || hash != "hash" {
				t.Fatalf("receipt: %v %q %v", id, hash, err)
			}
		})
	}
}

func TestVerificationUpdate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		reject bool
		stale  bool
		tamper bool
		want   error
	}{
		{name: "approved"}, {name: "rejected", reject: true},
		{name: "stale", stale: true, want: domain.ErrVersionConflict},
		{name: "immutable submitted details", tamper: true, want: domain.ErrVersionConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			entity, err := verification.New(uuid.New(), d.actor, c, 1, d.now)
			if err != nil {
				t.Fatal(err)
			}
			if err := d.verifications.Create(t.Context(), entity, uuid.New(), "hash"); err != nil {
				t.Fatal(err)
			}
			if tc.reject {
				err = entity.Reject(d.actor, "incorrect details", c, 1, d.now)
			} else {
				err = entity.Approve(d.actor, c, 1, d.now)
			}
			if err != nil {
				t.Fatal(err)
			}
			if tc.tamper {
				entity.SubmittedRegistration.Number = "changed"
			}
			if tc.stale {
				if err := d.verifications.Update(t.Context(), entity, 1); err != nil {
					t.Fatal(err)
				}
			}
			err = d.verifications.Update(t.Context(), entity, 1)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.want == nil {
				got, err := d.verifications.GetByID(t.Context(), c.ID, entity.ID)
				if err != nil || !reflect.DeepEqual(got, entity) {
					t.Fatalf("roundtrip: %+v %v", got, err)
				}
			}
		})
	}
}

func TestVerificationList(t *testing.T) {
	for _, tc := range []struct {
		name     string
		statuses []verification.Status
		want     int
	}{
		{
			name:     "complete history",
			statuses: []verification.Status{verification.Rejected, verification.Pending},
			want:     5,
		},
		{name: "only pending", statuses: []verification.Status{verification.Pending}, want: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			for i := int64(1); i <= 5; i++ {
				entity, err := verification.New(uuid.New(), d.actor, c, i, d.now)
				if err != nil {
					t.Fatal(err)
				}
				if err := d.verifications.Create(t.Context(), entity, uuid.New(), "hash"); err != nil {
					t.Fatal(err)
				}
				if i < 5 {
					if err := entity.Reject(d.actor, "", c, i, d.now); err != nil {
						t.Fatal(err)
					}
					if err := d.verifications.Update(t.Context(), entity, 1); err != nil {
						t.Fatal(err)
					}
				}
			}
			before := int64(0)
			count := 0
			previous := int64(6)
			for {
				page, err := d.verifications.List(t.Context(), c.ID, tc.statuses, 2, before)
				if err != nil {
					t.Fatal(err)
				}
				for _, request := range page.Requests {
					if request.Ordinal >= previous {
						t.Fatalf("unstable ordinal: %d after %d", request.Ordinal, previous)
					}
					previous = request.Ordinal
					count++
				}
				if page.NextOrdinal == 0 {
					break
				}
				before = page.NextOrdinal
			}
			if count != tc.want {
				t.Fatalf("count=%d, want %d", count, tc.want)
			}
		})
	}
}

func TestCompanyViewGetByID(t *testing.T) {
	for _, tc := range []struct {
		name     string
		statuses []verification.Status
		want     verification.State
	}{
		{name: "no requests", want: verification.Unverified},
		{
			name:     "pending",
			statuses: []verification.Status{verification.Pending},
			want:     verification.AwaitingReview,
		},
		{
			name:     "approved",
			statuses: []verification.Status{verification.Approved},
			want:     verification.Verified,
		},
		{
			name:     "latest rejection",
			statuses: []verification.Status{verification.Approved, verification.Rejected},
			want:     verification.Declined,
		},
		{
			name:     "latest superseded never falls back",
			statuses: []verification.Status{verification.Approved, verification.Approved, verification.Superseded},
			want:     verification.Unverified,
		},
		{
			name:     "cancelled",
			statuses: []verification.Status{verification.Cancelled},
			want:     verification.Unverified,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			c := d.company(t)
			lastID := uuid.Nil
			for i, status := range tc.statuses {
				entity, err := verification.New(uuid.New(), d.actor, c, int64(i+1), d.now)
				if err != nil {
					t.Fatal(err)
				}
				if err := d.verifications.Create(t.Context(), entity, uuid.New(), "hash"); err != nil {
					t.Fatal(err)
				}
				if status != verification.Pending {
					switch status {
					case verification.Approved, verification.Superseded:
						err = entity.Approve(d.actor, c, entity.Ordinal, d.now)
					case verification.Rejected:
						err = entity.Reject(d.actor, "", c, entity.Ordinal, d.now)
					case verification.Cancelled:
						changed := *c
						changed.Profile.Registration.Number = "other"
						err = entity.InvalidateIfRegistrationChanged(&changed, d.now)
					}
					if err != nil {
						t.Fatal(err)
					}
					if err := d.verifications.Update(t.Context(), entity, 1); err != nil {
						t.Fatal(err)
					}
					if status == verification.Superseded {
						changed := *c
						changed.Profile.Registration.Number = "other"
						if err := entity.InvalidateIfRegistrationChanged(&changed, d.now); err != nil {
							t.Fatal(err)
						}
						if err := d.verifications.Update(t.Context(), entity, 2); err != nil {
							t.Fatal(err)
						}
					}
				}
				lastID = entity.ID
			}
			got, err := d.view.GetByID(t.Context(), c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Company, c) || got.VerificationState != tc.want || got.LatestVerificationRequestID != lastID {
				t.Fatalf("view: %+v, want state %s, latest %s", got, tc.want, lastID)
			}
			if tc.want == verification.Verified {
				if !got.VerifiedAt.Equal(d.now) {
					t.Fatalf("verified at=%v", got.VerifiedAt)
				}
			} else if !got.VerifiedAt.IsZero() {
				t.Fatalf("unexpected verification timestamp: %v", got.VerifiedAt)
			}
		})
	}
}
