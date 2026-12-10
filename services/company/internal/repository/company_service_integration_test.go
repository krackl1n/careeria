package repository_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/integrations/requesthash"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
	companycase "github.com/krackl1n/careeria/services/company/internal/usecase/company"
)

func TestServiceCreateCompany(t *testing.T) {
	for _, tc := range []struct {
		name    string
		changed bool
		denied  error
		want    apperr.Kind
	}{
		{name: "replay returns existing company and owner"},
		{name: "different attributes", changed: true, want: apperr.AlreadyExists},
		{name: "authorization denied", denied: domain.ErrForbidden, want: apperr.Forbidden},
		{
			name:   "authorization unavailable",
			denied: errors.New("identity unavailable"),
			want:   apperr.Unavailable,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			first, owner := s.create(t)
			request := uuid.New()
			profile := first.Company.Profile
			created, m, err := s.companies.CreateCompany(t.Context(), s.db.actor, request, profile)
			requireKind(t, err, "")
			beforeEvents := countRows(t, s.db, "outbox_messages")
			if tc.changed {
				profile.Description = "different"
			}
			s.authorization.denied = tc.denied
			got, gotOwner, err := s.companies.CreateCompany(t.Context(), s.db.actor, request, profile)
			requireKind(t, err, tc.want)
			if tc.want == "" && (got.Company.ID != created.Company.ID || gotOwner.ID != m.ID || gotOwner.ID == owner.ID) {
				t.Fatal("creation replay changed aggregate IDs")
			}
			if countRows(t, s.db, "outbox_messages") != beforeEvents {
				t.Fatal("replay emitted duplicate events")
			}
			if countRows(t, s.db, "companies") != 2 {
				t.Fatal("replay duplicated company")
			}
		})
	}
}

func TestServiceUpdateCompany(t *testing.T) {
	for _, tc := range []struct {
		name     string
		approved bool
		legal    bool
		stale    bool
		want     apperr.Kind
		state    verification.State
	}{
		{name: "description preserves pending", state: verification.AwaitingReview},
		{name: "legal data cancels pending", legal: true, state: verification.Unverified},
		{
			name:     "legal data supersedes approved",
			approved: true,
			legal:    true,
			state:    verification.Unverified,
		},
		{name: "description preserves approved", approved: true, state: verification.Verified},
		{name: "stale version", stale: true, want: apperr.Aborted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			request, version, err := s.companies.SubmitVerification(t.Context(), s.db.actor, c.ID, uuid.New(), c.Version)
			requireKind(t, err, "")
			if tc.approved {
				_, version, err = s.companies.DecideVerification(t.Context(), uuid.New(), c.ID, request.ID, version, request.Version, verification.Approve, "")
				requireKind(t, err, "")
			}
			profile := c.Profile
			profile.Description = "new description"
			if tc.legal {
				profile.Registration.Number = "456"
			}
			if tc.stale {
				version--
			}
			got, err := s.companies.UpdateCompany(t.Context(), s.db.actor, c.ID, version, profile)
			requireKind(t, err, tc.want)
			if tc.want != "" {
				return
			}
			if got.VerificationState != tc.state || got.Company.Version != version+1 {
				t.Fatalf("unexpected result %+v", got)
			}
			latest, err := s.db.verifications.GetLatest(t.Context(), c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if tc.legal {
				expected := verification.Cancelled
				if tc.approved {
					expected = verification.Superseded
				}
				if latest.Status != expected {
					t.Fatalf("latest status=%s", latest.Status)
				}
			}
		})
	}
}

func TestServiceSubmitVerification(t *testing.T) {
	for _, tc := range []struct {
		name   string
		newKey bool
		want   apperr.Kind
	}{
		{name: "idempotent submission"}, {name: "second pending request", newKey: true, want: apperr.FailedPrecondition},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			key := uuid.New()
			first, version, err := s.companies.SubmitVerification(t.Context(), s.db.actor, c.ID, key, 1)
			requireKind(t, err, "")
			expected := int64(1)
			if tc.newKey {
				key = uuid.New()
				expected = version
			}
			second, gotVersion, err := s.companies.SubmitVerification(t.Context(), s.db.actor, c.ID, key, expected)
			requireKind(t, err, tc.want)
			if tc.want == "" && (second.ID != first.ID || gotVersion != version) {
				t.Fatal("submission replay changed response")
			}
			if countRows(t, s.db, "verification_requests") != 1 || s.companyVersion(t, c.ID) != 2 {
				t.Fatal("duplicate submission changed state")
			}
		})
	}
}

func TestServiceDecideVerification(t *testing.T) {
	for _, tc := range []struct {
		name     string
		decision verification.Decision
		stale    bool
		want     apperr.Kind
		state    verification.State
	}{
		{name: "approve", decision: verification.Approve, state: verification.Verified},
		{name: "reject", decision: verification.Reject, state: verification.Declined},
		{name: "invalid decision", decision: "OTHER", want: apperr.InvalidArgument},
		{name: "stale request", decision: verification.Approve, stale: true, want: apperr.Aborted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			request, version, err := s.companies.SubmitVerification(t.Context(), s.db.actor, c.ID, uuid.New(), 1)
			requireKind(t, err, "")
			expected := request.Version
			if tc.stale {
				expected++
			}
			got, _, err := s.companies.DecideVerification(t.Context(), uuid.New(), c.ID, request.ID, version, expected, tc.decision, "review")
			requireKind(t, err, tc.want)
			if tc.want == "" && got.VerificationState() != tc.state {
				t.Fatal("incorrect verification decision")
			}
		})
	}
}

func TestServiceBlockCompany(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
		want  apperr.Kind
	}{
		{name: "block"}, {name: "stale", stale: true, want: apperr.Aborted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			expected := c.Version
			if tc.stale {
				expected++
			}
			result, err := s.companies.BlockCompany(t.Context(), uuid.New(), c.ID, expected, "operator review")
			requireKind(t, err, tc.want)
			if tc.want == "" && result.Company.BlockReason != "operator review" {
				t.Fatal("block reason lost")
			}
		})
	}
}

func TestServiceUnblockCompany(t *testing.T) {
	for _, tc := range []struct {
		name    string
		blocked bool
		want    apperr.Kind
	}{
		{name: "unblock", blocked: true}, {name: "already active", want: apperr.FailedPrecondition},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, _ := s.create(t)
			c := created.Company
			if tc.blocked {
				got, err := s.companies.BlockCompany(t.Context(), uuid.New(), c.ID, 1, "review")
				requireKind(t, err, "")
				c = got.Company
			}
			got, err := s.companies.UnblockCompany(t.Context(), uuid.New(), c.ID, c.Version, "review complete")
			requireKind(t, err, tc.want)
			if tc.want == "" && (got.Company.BlockReason != "" || !got.Company.BlockedAt.IsZero()) {
				t.Fatal("unblock retained current block metadata")
			}
		})
	}
}

func TestServiceAuthorizationRechecksLocalRole(t *testing.T) {
	for _, tc := range []struct {
		name   string
		remove bool
	}{
		{name: "role changed after external check"}, {name: "removed after external check", remove: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newServices(t)
			created, owner := s.create(t)
			c := created.Company
			addOwner(t, s, c.ID)
			s.authorization.beforeReturn = func(action access.Action) {
				if action != access.UpdateCompany {
					return
				}
				err := s.db.tx.Do(t.Context(), func(ctx context.Context) error {
					if _, err := s.db.companies.AdvanceVersion(ctx, c.ID, 1, s.clock.now); err != nil {
						return err
					}
					var err error
					if tc.remove {
						err = owner.Remove(2, s.clock.now)
					} else {
						err = owner.ChangeRole(role.Admin, 2, s.clock.now)
					}
					if err != nil {
						return err
					}
					return s.db.members.Update(ctx, owner, 1)
				})
				if err != nil {
					t.Fatal(err)
				}
			}
			_, err := s.companies.UpdateCompany(t.Context(), s.db.actor, c.ID, 2, c.Profile)
			requireKind(t, err, apperr.Forbidden)
			if s.companyVersion(t, c.ID) != 2 {
				t.Fatal("denied command advanced company guard")
			}
		})
	}
}

type malformedEventEncoder struct{}

func (malformedEventEncoder) Encode(any) ([]byte, error) { return []byte(`[]`), nil }
func TestServiceCreateCompanyRollsBackOnOutboxFailure(t *testing.T) {
	for _, name := range []string{"company and first owner remain atomic"} {
		t.Run(name, func(t *testing.T) {
			s := newServices(t)
			service, err := companycase.NewService(
				s.db.companies,
				s.db.members,
				s.db.verifications,
				s.db.receipts,
				s.db.view,
				s.db.audit,
				s.db.outbox,
				s.db.tx,
				s.authorization,
				s.clock,
				serviceIDs{},
				malformedEventEncoder{},
				requesthash.Hasher{},
			)
			requireKind(t, err, "")
			reference := s.db.company(t)
			before := countRows(t, s.db, "companies")
			_, _, err = service.CreateCompany(t.Context(), s.db.actor, uuid.New(), reference.Profile)
			requireKind(t, err, apperr.Unavailable)
			if countRows(t, s.db, "companies") != before || countRows(t, s.db, "company_members") != 0 || countRows(t, s.db, "company_audit_events") != 0 {
				t.Fatal("failed outbox left partial changes")
			}
		})
	}
}
