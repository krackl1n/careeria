package offer

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	access "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	o "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
	policy "github.com/krackl1n/careeria/services/hiring/internal/domain/policy"
	events "github.com/krackl1n/careeria/services/hiring/internal/integrations/events"
	f "github.com/krackl1n/careeria/services/hiring/internal/testutil"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

func fixture(t *testing.T) (*Service, *f.Store, *f.Authorization, *f.Clock, *a.JobApplication, *o.JobOffer, uuid.UUID) {
	t.Helper()
	store := f.NewStore()
	auth := &f.Authorization{}
	clock := &f.Clock{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	actor := uuid.New()
	app, err := a.New(uuid.New(), uuid.New(), uuid.New(), actor, clock.Time)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.ChangeStage(a.StageScreening, actor, "", clock.Time); err != nil {
		t.Fatal(err)
	}
	if err := app.MarkInterview(actor, "", clock.Time); err != nil {
		t.Fatal(err)
	}
	store.Apps[app.ID] = app
	it, err := i.Schedule(
		uuid.New(),
		app.ID,
		i.TypeTechnical,
		i.FormatOnsite,
		clock.Time,
		clock.Time.Add(time.Hour),
		[]i.Participant{{UserID: actor, Role: i.RoleInterviewer}},
		"Office",
		clock.Time,
	)
	if err != nil {
		t.Fatal(err)
	}
	fb, err := i.NewFeedback(actor, 4, "good", clock.Time)
	if err != nil {
		t.Fatal(err)
	}
	if err := it.SubmitFeedback(fb, clock.Time); err != nil {
		t.Fatal(err)
	}
	if err := it.Complete(clock.Time); err != nil {
		t.Fatal(err)
	}
	store.Interviews[it.ID] = it
	of, err := o.Create(uuid.New(), app.ID, 100, o.CurrencyRUB, "Senior", clock.Time.Add(48*time.Hour), clock.Time)
	if err != nil {
		t.Fatal(err)
	}
	store.Offers[of.ID] = of
	ids := f.IDs{}
	svc, constructorErr := NewService(
		f.Offers{S: store},
		f.Applications{S: store},
		f.Outbox{S: store},
		auth,
		store,
		events.NewFactory(ids),
		clock,
		ids,
		f.Interviews{S: store},
		policy.NewOfferEligibilityPolicy(),
	)
	if constructorErr != nil {
		t.Fatal(constructorErr)
	}
	return svc, store, auth, clock, app, of, actor
}

func TestCreateOffer(t *testing.T) {
	for _, tc := range []struct {
		name                                       string
		noEvidence, foreignEvidence, stale, outbox bool
		secondEvent                                bool
		want                                       apperr.Type
	}{
		{name: "second event rollback", secondEvent: true, want: apperr.TypeUnavailable},
		{name: "success"},
		{name: "no feedback evidence", noEvidence: true, want: apperr.TypeConflict},
		{name: "foreign evidence", foreignEvidence: true, want: apperr.TypeConflict},
		{name: "stale application", stale: true, want: apperr.TypeAborted},
		{name: "outbox rollback", outbox: true, want: apperr.TypeUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, clock, app, of, actor := fixture(t)
			delete(store.Offers, of.ID)
			if tc.noEvidence {
				store.Interviews = map[uuid.UUID]*i.Interview{}
			}
			if tc.foreignEvidence {
				for _, it := range store.Interviews {
					it.ApplicationID = uuid.New()
				}
			}
			expected := app.Version
			if tc.stale {
				expected++
			}
			store.FailOutbox = tc.outbox
			if tc.secondEvent {
				store.FailOutboxAt = 2
			}
			id, err := s.CreateOffer(
				context.Background(),
				app.ID,
				actor,
				expected,
				100,
				o.CurrencyRUB,
				"Senior",
				clock.Time.Add(48*time.Hour),
			)
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if store.Apps[app.ID].CurrentStage != a.StageInterview || len(store.Offers) != 0 || len(store.Messages) != 0 {
					t.Fatal("failed create committed aggregate or event")
				}
				return
			}
			if err != nil || store.Offers[id] == nil || store.Apps[app.ID].CurrentStage != a.StageOfferPending || len(store.Messages) != 2 {
				t.Fatalf("create failed: %v", err)
			}
		})
	}
}

func TestAcceptOfferConcurrent(t *testing.T) {
	for _, tc := range []struct {
		name       string
		expired    bool
		wantStatus o.OfferStatus
		wantStage  a.PipelineStage
		wantEvents int
	}{
		{"same version accepted once", false, o.StatusAccepted, a.StageOfferAccepted, 2},
		{"deadline cannot be bypassed", true, o.StatusExpired, a.StageOfferPending, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, clock, app, of, actor := fixture(t)
			if err := app.MarkOfferPending(actor, clock.Time); err != nil {
				t.Fatal(err)
			}
			if err := of.Send(clock.Time); err != nil {
				t.Fatal(err)
			}
			if tc.expired {
				clock.Time = of.ExpiresAt
			}
			start := make(chan struct{})
			results := make(chan error, 2)
			for worker := 0; worker < 2; worker++ {
				go func(worker int) {
					<-start
					if tc.expired && worker == 1 {
						results <- s.ExpireOffer(context.Background(), of.ID, of.Version)
						return
					}
					results <- s.AcceptOffer(context.Background(), of.ID, actor, of.Version, app.Version)
				}(worker)
			}
			close(start)
			successes := 0
			for worker := 0; worker < 2; worker++ {
				err := <-results
				if err == nil {
					successes++
				} else if !apperr.IsType(err, apperr.TypeAborted) && !apperr.IsType(err, apperr.TypeConflict) {
					t.Fatalf("unexpected error: %v", err)
				}
			}
			if successes != 1 || store.Offers[of.ID].Status != tc.wantStatus ||
				store.Apps[app.ID].CurrentStage != tc.wantStage || len(store.Messages) != tc.wantEvents {
				t.Fatalf("inconsistent concurrent decisions: successes=%d, offer=%s, stage=%s, events=%d",
					successes, store.Offers[of.ID].Status, store.Apps[app.ID].CurrentStage, len(store.Messages))
			}
		})
	}
}

func TestSendOffer(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		stale, outbox, expired bool
		noEvidence             bool
		want                   apperr.Type
	}{
		{name: "success"}, {name: "missing interview evidence", noEvidence: true, want: apperr.TypeConflict},
		{name: "stale", stale: true, want: apperr.TypeAborted},
		{name: "outbox rollback", outbox: true, want: apperr.TypeUnavailable},
		{name: "deadline", expired: true, want: apperr.TypeConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, clock, app, of, actor := fixture(t)
			if err := app.MarkOfferPending(actor, clock.Time); err != nil {
				t.Fatal(err)
			}
			if tc.expired {
				clock.Time = of.ExpiresAt
			}
			expected := of.Version
			beforeOffer, beforeApp := of.Version, app.Version
			if tc.stale {
				expected++
			}
			store.FailOutbox = tc.outbox
			if tc.noEvidence {
				store.Interviews = map[uuid.UUID]*i.Interview{}
			}
			err := s.SendOffer(context.Background(), of.ID, actor, expected)
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if store.Offers[of.ID].Version != beforeOffer || store.Apps[app.ID].Version != beforeApp || len(store.Messages) != 0 {
					t.Fatal("failed command changed state or outbox")
				}
				return
			}
			if err != nil || store.Apps[app.ID].CurrentStage != a.StageOfferPending {
				t.Fatalf("command failed: %v", err)
			}
			if len(store.Messages) != 1 {
				t.Fatal("linked aggregate events lost")
			}
		})
	}
}

func TestAcceptOffer(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		stale, outbox, expired bool
		secondEvent            bool
		want                   apperr.Type
	}{
		{name: "second event rollback", secondEvent: true, want: apperr.TypeUnavailable},
		{name: "success"},
		{name: "stale", stale: true, want: apperr.TypeAborted},
		{name: "outbox rollback", outbox: true, want: apperr.TypeUnavailable},
		{name: "deadline", expired: true, want: apperr.TypeConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, clock, app, of, actor := fixture(t)
			if err := app.MarkOfferPending(actor, clock.Time); err != nil {
				t.Fatal(err)
			}
			if err := of.Send(clock.Time); err != nil {
				t.Fatal(err)
			}
			if tc.expired {
				clock.Time = of.ExpiresAt
			}
			expected := of.Version
			beforeOffer, beforeApp := of.Version, app.Version
			if tc.stale {
				expected++
			}
			store.FailOutbox = tc.outbox
			if tc.secondEvent {
				store.FailOutboxAt = 2
			}
			err := s.AcceptOffer(context.Background(), of.ID, actor, expected, app.Version)
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if store.Offers[of.ID].Version != beforeOffer || store.Apps[app.ID].Version != beforeApp || len(store.Messages) != 0 {
					t.Fatal("failed command changed state or outbox")
				}
				return
			}
			if err != nil || store.Apps[app.ID].CurrentStage != a.StageOfferAccepted {
				t.Fatalf("command failed: %v", err)
			}
			if len(store.Messages) != 2 {
				t.Fatal("linked aggregate events lost")
			}
		})
	}
}

func TestDeclineOffer(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		stale, outbox, expired bool
		secondEvent            bool
		want                   apperr.Type
	}{
		{name: "second event rollback", secondEvent: true, want: apperr.TypeUnavailable},
		{name: "success"},
		{name: "stale", stale: true, want: apperr.TypeAborted},
		{name: "outbox rollback", outbox: true, want: apperr.TypeUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, clock, app, of, actor := fixture(t)
			if err := app.MarkOfferPending(actor, clock.Time); err != nil {
				t.Fatal(err)
			}
			if err := of.Send(clock.Time); err != nil {
				t.Fatal(err)
			}
			if tc.expired {
				clock.Time = of.ExpiresAt
			}
			expected := of.Version
			beforeOffer, beforeApp := of.Version, app.Version
			if tc.stale {
				expected++
			}
			store.FailOutbox = tc.outbox
			if tc.secondEvent {
				store.FailOutboxAt = 2
			}
			err := s.DeclineOffer(context.Background(), of.ID, actor, expected, app.Version, "reason")
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if store.Offers[of.ID].Version != beforeOffer || store.Apps[app.ID].Version != beforeApp || len(store.Messages) != 0 {
					t.Fatal("failed command changed state or outbox")
				}
				return
			}
			if err != nil || store.Apps[app.ID].CurrentStage != a.StageInterview {
				t.Fatalf("command failed: %v", err)
			}
			if len(store.Messages) != 2 {
				t.Fatal("linked aggregate events lost")
			}
		})
	}
}

func TestRevokeOffer(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		stale, outbox, expired bool
		secondEvent            bool
		want                   apperr.Type
	}{
		{name: "second event rollback", secondEvent: true, want: apperr.TypeUnavailable},
		{name: "success"},
		{name: "stale", stale: true, want: apperr.TypeAborted},
		{name: "outbox rollback", outbox: true, want: apperr.TypeUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, clock, app, of, actor := fixture(t)
			if err := app.MarkOfferPending(actor, clock.Time); err != nil {
				t.Fatal(err)
			}
			if tc.expired {
				clock.Time = of.ExpiresAt
			}
			expected := of.Version
			beforeOffer, beforeApp := of.Version, app.Version
			if tc.stale {
				expected++
			}
			store.FailOutbox = tc.outbox
			if tc.secondEvent {
				store.FailOutboxAt = 2
			}
			err := s.RevokeOffer(context.Background(), of.ID, actor, expected, app.Version, "reason")
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if store.Offers[of.ID].Version != beforeOffer || store.Apps[app.ID].Version != beforeApp || len(store.Messages) != 0 {
					t.Fatal("failed command changed state or outbox")
				}
				return
			}
			if err != nil || store.Apps[app.ID].CurrentStage != a.StageInterview {
				t.Fatalf("command failed: %v", err)
			}
			if len(store.Messages) != 2 {
				t.Fatal("linked aggregate events lost")
			}
		})
	}
}

func TestExpireOffer(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		stale, outbox, expired bool
		repeat                 bool
		want                   apperr.Type
	}{
		{name: "success"}, {name: "repeat expiration", repeat: true},
		{name: "stale", stale: true, want: apperr.TypeAborted},
		{name: "outbox rollback", outbox: true, want: apperr.TypeUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, clock, app, of, actor := fixture(t)
			if err := app.MarkOfferPending(actor, clock.Time); err != nil {
				t.Fatal(err)
			}
			if err := of.Send(clock.Time); err != nil {
				t.Fatal(err)
			}
			clock.Time = of.ExpiresAt
			expected := of.Version
			beforeOffer, beforeApp := of.Version, app.Version
			if tc.stale {
				expected++
			}
			store.FailOutbox = tc.outbox
			err := s.ExpireOffer(context.Background(), of.ID, expected)
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if store.Offers[of.ID].Version != beforeOffer || store.Apps[app.ID].Version != beforeApp || len(store.Messages) != 0 {
					t.Fatal("failed command changed state or outbox")
				}
				return
			}
			if err != nil || store.Apps[app.ID].CurrentStage != a.StageOfferPending {
				t.Fatalf("command failed: %v", err)
			}
			if tc.repeat {
				if err := s.ExpireOffer(context.Background(), of.ID, expected); err != nil {
					t.Fatalf("retry: %v", err)
				}
			}
			if len(store.Messages) != 1 {
				t.Fatal("linked aggregate events lost")
			}
		})
	}
}

func TestGetOffer(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
	}{{"visible", false}, {"denied", true}} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, auth, _, _, of, actor := fixture(t)
			_ = of
			if tc.denied {
				auth.Err = access.ErrDenied
			}
			got, err := s.GetOffer(context.Background(), of.ID, actor)
			if tc.denied {
				if !apperr.IsType(err, apperr.TypeForbidden) {
					t.Fatal(err)
				}
				return
			}
			if err != nil || got.ID != of.ID {
				t.Fatalf("query failed: %v", err)
			}
		})
	}
}

func TestGetOfferByApplication(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
	}{{"visible", false}, {"denied", true}} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, auth, _, app, of, actor := fixture(t)
			_ = of
			if tc.denied {
				auth.Err = access.ErrDenied
			}
			got, err := s.GetOfferByApplication(context.Background(), app.ID, actor)
			if tc.denied {
				if !apperr.IsType(err, apperr.TypeForbidden) {
					t.Fatal(err)
				}
				return
			}
			if err != nil || got.ID != of.ID {
				t.Fatalf("query failed: %v", err)
			}
		})
	}
}
