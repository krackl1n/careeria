package repository_test

import (
	"testing"

	"github.com/google/uuid"

	company "github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func TestServiceConcurrentCompanyCreation(t *testing.T) {
	for _, tc := range []struct {
		name      string
		different bool
	}{
		{name: "same attributes return one company"}, {name: "different attributes conflict", different: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			key := uuid.New()
			type result struct {
				id  uuid.UUID
				err error
			}
			results := make(chan result, 2)
			start := make(chan struct{})
			for index := range 2 {
				go func() {
					<-start
					profile := company.Profile{Name: "Concurrent"}
					if index == 1 && tc.different {
						profile.Name = "Other"
					}
					c, _, err := s.companies.CreateCompany(t.Context(), s.db.actor, key, profile)
					id := uuid.Nil
					if c.Company != nil {
						id = c.Company.ID
					}
					results <- result{id: id, err: err}
				}()
			}
			close(start)
			failures := 0
			var id uuid.UUID
			for range 2 {
				got := <-results
				if got.err != nil {
					failures++
					requireKind(t, got.err, apperr.AlreadyExists)
					continue
				}
				if id != uuid.Nil && id != got.id {
					t.Fatal("same operation created different companies")
				}
				id = got.id
			}
			wantFailures := 0
			if tc.different {
				wantFailures = 1
			}
			if failures != wantFailures || countRows(t, s.db, "companies") != 1 || countRows(t, s.db, "company_members") != 1 || countRows(t, s.db, "outbox_messages") != 2 {
				t.Fatal("concurrent creation was not idempotent")
			}
		})
	}
}

func TestServiceConcurrentOwnerSuspension(t *testing.T) {
	for _, name := range []string{"only one of two owners can be suspended"} {
		t.Run(name, func(t *testing.T) {
			s := newServices(t)
			created, first := s.create(t)
			c := created.Company
			second := addOwner(t, s, c.ID)
			start := make(chan struct{})
			results := make(chan error, 2)
			for _, target := range []uuid.UUID{first.ID, second.ID} {
				go func() {
					<-start
					_, _, err := s.membership.SuspendMember(t.Context(), s.db.actor, c.ID, target, 1, 1, "review")
					results <- err
				}()
			}
			close(start)
			failures := 0
			for range 2 {
				if err := <-results; err != nil {
					failures++
					requireKind(t, err, apperr.Aborted)
				}
			}
			if failures != 1 {
				t.Fatalf("conflicts=%d", failures)
			}
			owners, err := s.db.members.CountActiveOwners(t.Context(), c.ID)
			if err != nil || owners != 1 {
				t.Fatalf("active owners=%d, error %v", owners, err)
			}
		})
	}
}

func TestServiceBlockRacesWithAcceptance(t *testing.T) {
	for _, name := range []string{"company guard serializes block and acceptance"} {
		t.Run(name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			inv, version, err := s.membership.InviteMember(t.Context(), s.db.actor, c.ID, uuid.New(), uuid.New(), 1, role.Admin, s.clock.now.AddDate(0, 0, 1))
			requireKind(t, err, "")
			type result struct {
				accepted bool
				err      error
			}
			start := make(chan struct{})
			results := make(chan result, 2)
			go func() {
				<-start
				_, _, _, err := s.membership.AcceptInvitation(t.Context(), inv.InviteeIdentityID, c.ID, inv.ID, version, 1)
				results <- result{accepted: true, err: err}
			}()
			go func() {
				<-start
				_, err := s.companies.BlockCompany(t.Context(), uuid.New(), c.ID, version, "review")
				results <- result{err: err}
			}()
			close(start)
			successes := 0
			accepted := false
			for range 2 {
				got := <-results
				if got.err != nil {
					requireKind(t, got.err, apperr.Aborted)
				} else {
					successes++
					accepted = got.accepted
				}
			}
			if successes != 1 {
				t.Fatalf("successes=%d", successes)
			}
			membership, err := s.db.members.GetByIdentity(t.Context(), c.ID, inv.InviteeIdentityID)
			if accepted {
				if err != nil || membership.Status != member.Active {
					t.Fatalf("accepted membership missing: %+v %v", membership, err)
				}
			} else if membership != nil {
				t.Fatal("blocked acceptance created membership")
			}
		})
	}
}

func TestServiceVerificationDecisionRacesWithLegalChange(t *testing.T) {
	for _, decision := range []verification.Decision{verification.Approve, verification.Reject} {
		t.Run(string(decision), func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			request, version, err := s.companies.SubmitVerification(t.Context(), s.db.actor, c.ID, uuid.New(), 1)
			requireKind(t, err, "")
			start := make(chan struct{})
			results := make(chan error, 2)
			go func() {
				<-start
				profile := c.Profile
				profile.Registration.Number = "changed"
				_, err := s.companies.UpdateCompany(t.Context(), s.db.actor, c.ID, version, profile)
				results <- err
			}()
			go func() {
				<-start
				_, _, err := s.companies.DecideVerification(t.Context(), uuid.New(), c.ID, request.ID, version, 1, decision, "review")
				results <- err
			}()
			close(start)
			successes := 0
			for range 2 {
				if err := <-results; err != nil {
					requireKind(t, err, apperr.Aborted)
				} else {
					successes++
				}
			}
			if successes != 1 {
				t.Fatalf("successes=%d", successes)
			}
			current, err := s.db.companies.GetByID(t.Context(), c.ID)
			if err != nil {
				t.Fatal(err)
			}
			latest, err := s.db.verifications.GetLatest(t.Context(), c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if current.Profile.Registration.Number == "changed" && latest.Status != verification.Cancelled {
				t.Fatalf("stale decision survived changed legal data: %s", latest.Status)
			}
		})
	}
}
