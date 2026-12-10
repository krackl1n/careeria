package verification

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/registration"
)

func verification(t *testing.T) (*Request, *company.Company) {
	t.Helper()
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	parent, err := company.New(
		uuid.New(),
		company.Profile{
			Name:         "Employer",
			Registration: registration.Details{LegalName: "Employer LLC", Country: "RU", Number: "123"},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	request, err := New(uuid.New(), uuid.New(), parent, 1, now)
	if err != nil {
		t.Fatal(err)
	}

	return request, parent
}

func TestNew(t *testing.T) {
	for _, tc := range []struct {
		name       string
		incomplete bool
		blocked    bool
		want       error
	}{
		{name: "complete registration"}, {name: "missing registration", incomplete: true, want: domain.ErrInvalid}, {name: "blocked company", blocked: true, want: domain.ErrState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base, parent := verification(t)
			if tc.incomplete {
				parent.Profile.Registration.Number = ""
			}
			if tc.blocked {
				if err := parent.Block(uuid.New(), "review", base.SubmittedAt); err != nil {
					t.Fatal(err)
				}
			}
			request, err := New(uuid.New(), uuid.New(), parent, 2, base.SubmittedAt)
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err != nil {
				return
			}
			before := request.SubmittedRegistration
			parent.Profile.Registration.Number = "updated"
			if request.SubmittedRegistration != before || request.Status != Pending || request.Ordinal != 2 {
				t.Fatal("submission did not keep its registration values")
			}
		})
	}
}

func TestApprove(t *testing.T) {
	for _, tc := range []struct {
		name    string
		changed bool
		old     bool
		foreign bool
		decided bool
		want    error
	}{
		{name: "current request"}, {name: "changed registration", changed: true, want: domain.ErrStaleVerification}, {name: "older request", old: true, want: domain.ErrStaleVerification}, {name: "foreign company", foreign: true, want: domain.ErrStaleVerification}, {name: "already decided", decided: true, want: domain.ErrState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request, parent := verification(t)
			reviewer := uuid.New()
			if tc.changed {
				parent.Profile.Registration.Number = "456"
			}
			if tc.foreign {
				parent.ID = uuid.New()
			}
			latest := int64(1)
			if tc.old {
				latest = 2
			}
			if tc.decided {
				if err := request.Reject(reviewer, "reason", parent, 1, request.SubmittedAt); err != nil {
					t.Fatal(err)
				}
			}
			before := *request
			now := request.SubmittedAt.Add(time.Minute)
			err := request.Approve(reviewer, parent, latest, now)
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err != nil {
				if *request != before {
					t.Fatal("failed decision mutated request")
				}
				return
			}
			if request.Status != Approved || request.DecidedBy != reviewer || request.DecidedAt != now || request.VerificationState() != Verified {
				t.Fatal("approval metadata lost")
			}
		})
	}
}

func TestReject(t *testing.T) {
	for _, tc := range []struct {
		name string
		old  bool
		want error
	}{{"current request", false, nil}, {"older request", true, domain.ErrStaleVerification}} {
		t.Run(tc.name, func(t *testing.T) {
			request, parent := verification(t)
			before := *request
			latest := int64(1)
			if tc.old {
				latest = 2
			}
			reviewer := uuid.New()
			err := request.Reject(reviewer, "registration mismatch", parent, latest, request.SubmittedAt.Add(time.Minute))
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err != nil {
				if *request != before {
					t.Fatal("failed rejection mutated request")
				}
				return
			}
			if request.Status != Rejected || request.DecisionReason != "registration mismatch" || request.DecidedBy != reviewer || request.VerificationState() != Declined {
				t.Fatal("rejection metadata lost")
			}
		})
	}
}

func TestInvalidateIfRegistrationChanged(t *testing.T) {
	for _, tc := range []struct {
		name     string
		approved bool
		changed  bool
		want     Status
	}{
		{"pending registration changed", false, true, Cancelled},
		{"approved registration changed", true, true, Superseded},
		{"description does not cancel pending", false, false, Pending},
		{"description does not invalidate approval", true, false, Approved},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request, parent := verification(t)
			if tc.approved {
				if err := request.Approve(uuid.New(), parent, 1, request.SubmittedAt); err != nil {
					t.Fatal(err)
				}
			}
			before := *request
			profile := parent.Profile
			profile.Description = "New description"
			if tc.changed {
				profile.Registration.Number = "456"
			}
			now := request.SubmittedAt.Add(time.Minute)
			if _, err := parent.ReviseProfile(profile, now); err != nil {
				t.Fatal(err)
			}
			if err := request.InvalidateIfRegistrationChanged(parent, now); err != nil {
				t.Fatal(err)
			}
			if request.Status != tc.want {
				t.Fatal("registration change did not invalidate verification")
			}
			if !tc.changed && *request != before {
				t.Fatal("unrelated profile change mutated verification")
			}
			if tc.changed && request.Version != before.Version+1 {
				t.Fatal("invalidation did not advance request version")
			}
			if tc.approved && (request.DecidedBy != before.DecidedBy || request.DecidedAt != before.DecidedAt) {
				t.Fatal("invalidation erased review history")
			}
			if tc.changed && (request.VerificationState() != Unverified || !request.VerifiedAt().IsZero()) {
				t.Fatal("invalidated request remained verified")
			}
		})
	}
}

func TestVerificationState(t *testing.T) {
	for _, tc := range []struct {
		name    string
		request *Request
		want    State
	}{
		{"absent", nil, Unverified}, {"pending", &Request{Status: Pending}, AwaitingReview}, {"approved", &Request{Status: Approved}, Verified}, {"rejected", &Request{Status: Rejected}, Declined}, {"cancelled", &Request{Status: Cancelled}, Unverified}, {"superseded", &Request{Status: Superseded}, Unverified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.request.VerificationState(); got != tc.want {
				t.Fatalf("got=%s,want=%s", got, tc.want)
			}
		})
	}
}
