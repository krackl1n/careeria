package application

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	access "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	policy "github.com/krackl1n/careeria/services/hiring/internal/domain/policy"
	events "github.com/krackl1n/careeria/services/hiring/internal/integrations/events"
	f "github.com/krackl1n/careeria/services/hiring/internal/testutil"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

func fixture(t *testing.T) (*Service, *f.Store, *f.Authorization, *f.Clock, *a.JobApplication, uuid.UUID) {
	t.Helper()
	store := f.NewStore()
	auth := &f.Authorization{}
	clock := &f.Clock{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	actor := uuid.New()
	app, err := a.New(uuid.New(), uuid.New(), uuid.New(), actor, clock.Time)
	if err != nil {
		t.Fatal(err)
	}
	store.Apps[app.ID] = app
	ids := f.IDs{}
	svc, constructorErr := NewService(
		f.Applications{S: store},
		f.Interviews{S: store},
		f.Outbox{S: store},
		auth,
		policy.NewOfferEligibilityPolicy(),
		store,
		events.NewFactory(ids),
		clock,
		ids,
		allowedEligibility{},
	)
	if constructorErr != nil {
		t.Fatal(constructorErr)
	}
	return svc, store, auth, clock, app, actor
}

func TestApplyVacancy(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		duplicate, denied, outbox bool
		want                      apperr.Type
	}{
		{name: "success"},
		{name: "duplicate", duplicate: true, want: apperr.TypeConflict},
		{name: "denied", denied: true, want: apperr.TypeForbidden},
		{name: "outbox rollback", outbox: true, want: apperr.TypeUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, auth, _, app, actor := fixture(t)
			vacancy, candidate := uuid.New(), uuid.New()
			if tc.duplicate {
				vacancy = app.VacancyID
				candidate = app.CandidateID
			}
			if tc.denied {
				auth.Err = access.ErrDenied
			}
			store.FailOutbox = tc.outbox
			id, err := s.ApplyVacancy(context.Background(), vacancy, candidate, actor, a.Submission{})
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if len(store.Apps) != 1 || len(store.Messages) != 0 {
					t.Fatal("failed apply committed aggregate or event")
				}
				return
			}
			if err != nil || store.Apps[id] == nil || len(store.Messages) != 1 {
				t.Fatalf("apply failed: %v", err)
			}
		})
	}
}

func TestChangeStage(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		stale, denied, outbox bool
		want                  apperr.Type
	}{
		{name: "success"},
		{name: "stale", stale: true, want: apperr.TypeAborted},
		{name: "denied", denied: true, want: apperr.TypeForbidden},
		{name: "outbox rollback", outbox: true, want: apperr.TypeUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, auth, _, app, actor := fixture(t)
			expected := int64(1)
			if tc.stale {
				expected = 2
			}
			if tc.denied {
				auth.Err = access.ErrDenied
			}
			store.FailOutbox = tc.outbox
			err := s.ChangeStage(context.Background(), app.ID, actor, expected, a.StageScreening, "screen")
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if store.Apps[app.ID].Version != 1 || len(store.Messages) != 0 {
					t.Fatal("failed command committed root or event")
				}
				return
			}
			if err != nil || store.Apps[app.ID].CurrentStage != a.StageScreening || len(store.Messages) != 1 {
				t.Fatalf("command failed: %v", err)
			}
		})
	}
}

func TestPromoteToInterview(t *testing.T) {
	for _, tc := range []struct {
		name   string
		stage  a.PipelineStage
		outbox bool
		want   apperr.Type
	}{
		{"screening", a.StageScreening, false, 0},
		{"assessment", a.StageTechAssessment, false, 0},
		{"invalid stage", a.StageApplied, false, apperr.TypeConflict},
		{"outbox rollback", a.StageScreening, true, apperr.TypeUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, clock, app, actor := fixture(t)
			if tc.stage != a.StageApplied {
				if err := app.ChangeStage(a.StageScreening, actor, "screen", clock.Time); err != nil {
					t.Fatal(err)
				}
			}
			if tc.stage == a.StageTechAssessment {
				if err := app.ChangeStage(tc.stage, actor, "assess", clock.Time); err != nil {
					t.Fatal(err)
				}
			}
			store.FailOutbox = tc.outbox
			err := s.PromoteToInterview(context.Background(), app.ID, actor, app.Version, "promoted")
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) || store.Apps[app.ID].Version != app.Version || len(store.Messages) != 0 {
					t.Fatalf("failed promotion changed state: %v", err)
				}
				return
			}
			if err != nil || store.Apps[app.ID].CurrentStage != a.StageInterview || len(store.Messages) != 1 {
				t.Fatalf("promotion failed: %v", err)
			}
		})
	}
}

func TestRejectApplication(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		stale, denied, outbox bool
		want                  apperr.Type
	}{
		{name: "success"},
		{name: "stale", stale: true, want: apperr.TypeAborted},
		{name: "denied", denied: true, want: apperr.TypeForbidden},
		{name: "outbox rollback", outbox: true, want: apperr.TypeUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, auth, _, app, actor := fixture(t)
			expected := int64(1)
			if tc.stale {
				expected = 2
			}
			if tc.denied {
				auth.Err = access.ErrDenied
			}
			store.FailOutbox = tc.outbox
			err := s.RejectApplication(context.Background(), app.ID, actor, expected, a.RejectCodeNotQualified, "reason")
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if store.Apps[app.ID].Version != 1 || len(store.Messages) != 0 {
					t.Fatal("failed command committed root or event")
				}
				return
			}
			if err != nil || store.Apps[app.ID].CurrentStage != a.StageRejected || len(store.Messages) != 1 {
				t.Fatalf("command failed: %v", err)
			}
		})
	}
}

func TestWithdrawApplication(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		stale, denied, outbox bool
		want                  apperr.Type
	}{
		{name: "success"},
		{name: "stale", stale: true, want: apperr.TypeAborted},
		{name: "denied", denied: true, want: apperr.TypeForbidden},
		{name: "outbox rollback", outbox: true, want: apperr.TypeUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, auth, _, app, actor := fixture(t)
			expected := int64(1)
			if tc.stale {
				expected = 2
			}
			if tc.denied {
				auth.Err = access.ErrDenied
			}
			store.FailOutbox = tc.outbox
			err := s.WithdrawApplication(context.Background(), app.ID, actor, expected, "withdraw")
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if store.Apps[app.ID].Version != 1 || len(store.Messages) != 0 {
					t.Fatal("failed command committed root or event")
				}
				return
			}
			if err != nil || store.Apps[app.ID].CurrentStage != a.StageWithdrawn || len(store.Messages) != 1 {
				t.Fatalf("command failed: %v", err)
			}
		})
	}
}

func TestHandleAssessmentResult(t *testing.T) {
	for _, tc := range []struct {
		name          string
		passed, stale bool
	}{{"passed", true, false}, {"failed", false, false}, {"stale event", true, true}} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, clock, app, actor := fixture(t)
			if err := app.ChangeStage(a.StageScreening, actor, "", clock.Time); err != nil {
				t.Fatal(err)
			}
			if err := app.ChangeStage(a.StageTechAssessment, actor, "", clock.Time); err != nil {
				t.Fatal(err)
			}
			expected := app.Version
			if tc.stale {
				expected++
			}
			before := app.Version
			err := s.HandleAssessmentResult(context.Background(), app.ID, actor, expected, 80, tc.passed)
			if tc.stale {
				if !apperr.IsType(err, apperr.TypeAborted) || store.Apps[app.ID].Version != before {
					t.Fatal("stale event changed stage")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := a.StageRejected
			if tc.passed {
				want = a.StageInterview
			}
			if store.Apps[app.ID].CurrentStage != want || len(store.Messages) != 1 {
				t.Fatal("assessment stage or event lost")
			}
		})
	}
}

func TestGetApplication(t *testing.T) {
	for _, tc := range []struct {
		name                string
		denied, unavailable bool
		want                apperr.Type
	}{
		{name: "visible"},
		{name: "denied", denied: true, want: apperr.TypeForbidden},
		{name: "authorization offline", unavailable: true, want: apperr.TypeUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, auth, _, app, actor := fixture(t)
			if tc.denied {
				auth.Err = access.ErrDenied
			}
			if tc.unavailable {
				auth.Err = access.ErrUnavailable
			}
			got, err := s.GetApplication(context.Background(), app.ID, actor)
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				return
			}
			if err != nil || got == nil {
				t.Fatalf("query failed: %v", err)
			}
		})
	}
}

func TestGetPipelineHistory(t *testing.T) {
	for _, tc := range []struct {
		name                string
		denied, unavailable bool
		want                apperr.Type
	}{
		{name: "visible"},
		{name: "denied", denied: true, want: apperr.TypeForbidden},
		{name: "authorization offline", unavailable: true, want: apperr.TypeUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, auth, _, app, actor := fixture(t)
			if tc.denied {
				auth.Err = access.ErrDenied
			}
			if tc.unavailable {
				auth.Err = access.ErrUnavailable
			}
			got, err := s.GetPipelineHistory(context.Background(), app.ID, actor)
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				return
			}
			if err != nil || got == nil {
				t.Fatalf("query failed: %v", err)
			}
		})
	}
}

type allowedEligibility struct{}

func (allowedEligibility) RequireApplicable(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (a.VacancySnapshot, error) {
	return a.VacancySnapshot{}, nil
}

func (allowedEligibility) ResumeTitle(context.Context, uuid.UUID, uuid.UUID, string, string) (string, error) {
	return "CV.pdf", nil
}

func TestInterviewReview(t *testing.T) {
	for _, review := range []string{"REQUESTED", "DECLINED", "APPROVED"} {
		t.Run(review, func(t *testing.T) {
			s, store, _, clock, app, actor := fixture(t)
			if err := app.ChangeStage(a.StageScreening, actor, "screen", clock.Time); err != nil {
				t.Fatal(err)
			}
			app.ReviewStatus = review
			version := app.Version
			err := s.ChangeStage(context.Background(), app.ID, actor, version, a.StageInterview, "technical interview")
			saved := store.Apps[app.ID]
			if review == "APPROVED" {
				if err != nil || saved.CurrentStage != a.StageInterview || saved.Version != version+1 || len(store.Messages) != 1 {
					t.Fatalf("expected one transition after approval: %v", err)
				}
				return
			}
			if !apperr.IsType(err, apperr.TypeConflict) || saved.CurrentStage != a.StageScreening || saved.Version != version || len(store.Messages) != 0 {
				t.Fatalf("unapproved interview changed the application: %v", err)
			}
		})
	}
}
