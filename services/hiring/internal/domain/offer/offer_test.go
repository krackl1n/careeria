package offer

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
)

func fixture(t *testing.T) *JobOffer {
	t.Helper()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	of, err := Create(uuid.New(), uuid.New(), 100, CurrencyRUB, "Senior", now.Add(48*time.Hour), now)
	if err != nil {
		t.Fatal(err)
	}
	return of
}

func TestCreate(t *testing.T) {
	for _, tc := range []struct {
		name     string
		duration time.Duration
		valid    bool
	}{
		{"minimum", 24 * time.Hour, true},
		{"longer", 48 * time.Hour, true},
		{"too short", 12 * time.Hour, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			of, err := Create(uuid.New(), uuid.New(), 100, CurrencyRUB, "Senior", now.Add(tc.duration), now)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err == nil && (of.Status != StatusDraft || of.Version != 1) {
				t.Fatal("wrong creation state")
			}
		})
	}
}

func TestSend(t *testing.T) {
	for _, tc := range []struct {
		name    string
		expired bool
		valid   bool
	}{{"send", false, true}, {"deadline", true, false}} {
		t.Run(tc.name, func(t *testing.T) {
			of := fixture(t)
			before := *of
			now := of.UpdatedAt
			if tc.expired {
				now = of.ExpiresAt
			}
			err := of.Send(now)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil && (!errors.Is(err, ErrOfferExpired) || !reflect.DeepEqual(before, *of)) {
				t.Fatal("expired send changed the aggregate")
			}
			if err == nil && of.Status != StatusSent {
				t.Fatal("offer not sent")
			}
		})
	}
}

func TestAccept(t *testing.T) {
	for _, tc := range []struct {
		name           string
		deadlineOffset time.Duration
		valid          bool
	}{
		{"before deadline", -time.Nanosecond, true},
		{"at deadline", 0, false},
		{"after deadline", time.Second, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			of := fixture(t)
			if err := of.Send(of.CreatedAt); err != nil {
				t.Fatal(err)
			}
			before := *of
			err := of.Accept(of.ExpiresAt.Add(tc.deadlineOffset))
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil && (!errors.Is(err, ErrOfferExpired) || !reflect.DeepEqual(before, *of)) {
				t.Fatal("rejected acceptance mutated offer")
			}
			if err == nil && of.Status != StatusAccepted {
				t.Fatal("acceptance lost")
			}
		})
	}
}

func TestDecline(t *testing.T) {
	for _, tc := range []struct {
		name  string
		sent  bool
		valid bool
	}{{"sent", true, true}, {"draft", false, false}} {
		t.Run(tc.name, func(t *testing.T) {
			of := fixture(t)
			if tc.sent {
				if err := of.Send(of.CreatedAt); err != nil {
					t.Fatal(err)
				}
			}
			before := *of
			err := of.Decline("reason", of.UpdatedAt)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil && !reflect.DeepEqual(before, *of) {
				t.Fatal("invalid decline mutated offer")
			}
			if err == nil && of.Status != StatusDeclined {
				t.Fatal("decline lost")
			}
		})
	}
}

func TestRevoke(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status OfferStatus
		valid  bool
	}{{"draft", StatusDraft, true}, {"sent", StatusSent, true}, {"accepted", StatusAccepted, false}} {
		t.Run(tc.name, func(t *testing.T) {
			of := fixture(t)
			of.Status = tc.status
			before := *of
			err := of.Revoke("reason", of.UpdatedAt)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil && !reflect.DeepEqual(before, *of) {
				t.Fatal("invalid revocation mutated offer")
			}
			if err == nil && of.Status != StatusRevoked {
				t.Fatal("revocation lost")
			}
		})
	}
}

func TestExpire(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		alreadyExpired, early bool
		want                  error
	}{
		{name: "deadline"},
		{name: "retry", alreadyExpired: true},
		{name: "early", early: true, want: ErrOfferNotExpired},
	} {
		t.Run(tc.name, func(t *testing.T) {
			of := fixture(t)
			if err := of.Send(of.CreatedAt); err != nil {
				t.Fatal(err)
			}
			if tc.alreadyExpired {
				if err := of.Expire(of.ExpiresAt); err != nil {
					t.Fatal(err)
				}
			}
			before := *of
			now := of.ExpiresAt
			if tc.early {
				now = of.CreatedAt
			}
			err := of.Expire(now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
			if (tc.alreadyExpired || err != nil) && !reflect.DeepEqual(before, *of) {
				t.Fatal("retry or failed expiration mutated offer")
			}
		})
	}
}
