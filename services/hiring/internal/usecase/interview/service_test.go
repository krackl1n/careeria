package interview

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	access "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	events "github.com/krackl1n/careeria/services/hiring/internal/integrations/events"
	f "github.com/krackl1n/careeria/services/hiring/internal/testutil"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

type rooms struct {
	provisions, teardowns, accesses int
	failCleanup                     bool
}

func (r *rooms) Provision(
	ctx context.Context,
	_ i.MeetingFormat,
	_, _ uuid.UUID,
	_ i.InterviewType,
	_, _ time.Time,
	_ string,
) (string, error) {
	if f.InTransaction(ctx) {
		return "", errors.New("meeting provision inside SQL transaction")
	}
	r.provisions++
	return "Office", nil
}

func (r *rooms) Access(ctx context.Context, _ i.MeetingFormat, _, _ uuid.UUID, _ i.ParticipantRole, _ string) (i.MeetingAccess, error) {
	if f.InTransaction(ctx) {
		return i.MeetingAccess{}, errors.New("access inside SQL transaction")
	}
	r.accesses++
	return i.MeetingAccess{JoinURL: "Office"}, nil
}

func (r *rooms) Teardown(ctx context.Context, _ i.MeetingFormat, _ uuid.UUID, _ string) error {
	if f.InTransaction(ctx) {
		return errors.New("cleanup inside SQL transaction")
	}
	r.teardowns++
	if r.failCleanup {
		return errors.New("cleanup unavailable")
	}
	return nil
}

func fixture(t *testing.T) (*Service, *f.Store, *f.Authorization, *f.Clock, *a.JobApplication, *i.Interview, uuid.UUID, *rooms) {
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
	store.Apps[app.ID] = app
	it, err := i.Schedule(
		uuid.New(),
		app.ID,
		i.TypeTechnical,
		i.FormatOnsite,
		clock.Time.Add(time.Hour),
		clock.Time.Add(2*time.Hour),
		[]i.Participant{{UserID: actor, Role: i.RoleInterviewer}},
		"Office",
		clock.Time,
	)
	if err != nil {
		t.Fatal(err)
	}
	store.Interviews[it.ID] = it
	ids := f.IDs{}
	rooms := &rooms{}
	s, constructorErr := NewService(
		f.Interviews{S: store},
		f.Applications{S: store},
		rooms,
		f.Outbox{S: store},
		auth,
		store,
		events.NewFactory(ids),
		clock,
		ids,
	)
	if constructorErr != nil {
		t.Fatal(constructorErr)
	}
	return s, store, auth, clock, app, it, actor, rooms
}

func TestScheduleInterview(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		invalid, outbox, denied bool
		want                    apperr.Type
	}{
		{name: "success"},
		{name: "invalid dates", invalid: true, want: apperr.TypeInvalidArgument},
		{name: "denied", denied: true, want: apperr.TypeForbidden},
		{name: "outbox rollback", outbox: true, want: apperr.TypeUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, auth, clock, app, _, actor, room := fixture(t)
			if tc.denied {
				auth.Err = access.ErrDenied
			}
			store.FailOutbox = tc.outbox
			start := clock.Time.Add(time.Hour)
			end := clock.Time.Add(2 * time.Hour)
			if tc.invalid {
				end = start
			}
			id, err := s.ScheduleInterview(
				context.Background(),
				app.ID,
				actor,
				i.TypeTechnical,
				i.FormatOnsite,
				start,
				end,
				[]i.Participant{{UserID: actor, Role: i.RoleInterviewer}},
				"Office",
			)
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if len(store.Interviews) != 1 || len(store.Messages) != 0 {
					t.Fatal("failed schedule committed state")
				}
				if tc.invalid && room.provisions != 0 {
					t.Fatal("invalid request created external room")
				}
				if tc.outbox && room.teardowns != 1 {
					t.Fatal("failed transaction leaked room")
				}
				return
			}
			if err != nil || store.Interviews[id] == nil || len(store.Messages) != 1 {
				t.Fatalf("schedule failed: %v", err)
			}
		})
	}
}

func TestCompleteInterview(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		stale, outbox, observer bool
		want                    apperr.Type
	}{
		{name: "success"},
		{name: "stale", stale: true, want: apperr.TypeAborted},
		{name: "outbox rollback", outbox: true, want: apperr.TypeUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, _, _, it, actor, room := fixture(t)
			if tc.observer {
				it.Participants[0].Role = i.RoleObserver
			}
			expected := int64(1)
			if tc.stale {
				expected = 2
			}
			store.FailOutbox = tc.outbox
			err := s.CompleteInterview(context.Background(), it.ID, actor, expected)
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if store.Interviews[it.ID].Version != 1 || len(store.Messages) != 0 {
					t.Fatal("failed operation changed state or outbox")
				}
				if room.teardowns != 0 {
					t.Fatal("failed transaction destroyed active meeting")
				}
				return
			}
			if err != nil || store.Interviews[it.ID].Status != i.StatusCompleted || len(store.Messages) != 1 {
				t.Fatalf("operation failed: %v", err)
			}
		})
	}
}

func TestCancelInterview(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		stale, outbox, observer bool
		want                    apperr.Type
	}{
		{name: "success"},
		{name: "stale", stale: true, want: apperr.TypeAborted},
		{name: "outbox rollback", outbox: true, want: apperr.TypeUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, _, _, it, actor, room := fixture(t)
			if tc.observer {
				it.Participants[0].Role = i.RoleObserver
			}
			expected := int64(1)
			if tc.stale {
				expected = 2
			}
			store.FailOutbox = tc.outbox
			err := s.CancelInterview(context.Background(), it.ID, actor, expected, "reason")
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if store.Interviews[it.ID].Version != 1 || len(store.Messages) != 0 {
					t.Fatal("failed operation changed state or outbox")
				}
				if room.teardowns != 0 {
					t.Fatal("failed transaction destroyed active meeting")
				}
				return
			}
			if err != nil || store.Interviews[it.ID].Status != i.StatusCancelled || len(store.Messages) != 1 {
				t.Fatalf("operation failed: %v", err)
			}
			if room.teardowns != 1 {
				t.Fatal("cancelled meeting not released")
			}
		})
	}
}

func TestSubmitFeedback(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		stale, outbox, observer bool
		want                    apperr.Type
	}{
		{name: "success"},
		{name: "stale", stale: true, want: apperr.TypeAborted},
		{name: "outbox rollback", outbox: true, want: apperr.TypeUnavailable},
		{name: "observer", observer: true, want: apperr.TypeForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, _, _, it, actor, room := fixture(t)
			if tc.observer {
				it.Participants[0].Role = i.RoleObserver
			}
			expected := int64(1)
			if tc.stale {
				expected = 2
			}
			store.FailOutbox = tc.outbox
			err := s.SubmitFeedback(context.Background(), it.ID, actor, expected, 4, "notes")
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if store.Interviews[it.ID].Version != 1 || len(store.Messages) != 0 {
					t.Fatal("failed operation changed state or outbox")
				}
				if room.teardowns != 0 {
					t.Fatal("failed transaction destroyed active meeting")
				}
				return
			}
			if err != nil || store.Interviews[it.ID].Status != i.StatusScheduled || len(store.Messages) != 1 {
				t.Fatalf("operation failed: %v", err)
			}
		})
	}
}

func TestGetMeetingAccess(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		foreign, cancelled, denied bool
		want                       apperr.Type
	}{
		{name: "participant"},
		{name: "foreign actor", foreign: true, want: apperr.TypeForbidden},
		{name: "cancelled", cancelled: true, want: apperr.TypeConflict},
		{name: "denied", denied: true, want: apperr.TypeForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, auth, clock, _, it, actor, rooms := fixture(t)
			if tc.foreign {
				actor = uuid.New()
			}
			if tc.cancelled {
				if err := it.Cancel("", clock.Time); err != nil {
					t.Fatal(err)
				}
			}
			if tc.denied {
				auth.Err = access.ErrDenied
			}
			got, err := s.GetMeetingAccess(context.Background(), it.ID, actor)
			if tc.want != 0 {
				if !apperr.IsType(err, tc.want) {
					t.Fatalf("error=%v", err)
				}
				if rooms.accesses != 0 {
					t.Fatal("unauthorized actor obtained meeting credentials")
				}
				return
			}
			if err != nil || got.JoinURL != "Office" {
				t.Fatalf("access failed: %v", err)
			}
		})
	}
}

func TestCancelInterviewCleanupRetry(t *testing.T) {
	for _, tc := range []struct {
		name         string
		firstFailure bool
	}{{"cleanup success", false}, {"retry cleanup after committed cancel", true}} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, _, _, it, actor, rooms := fixture(t)
			rooms.failCleanup = tc.firstFailure
			err := s.CancelInterview(context.Background(), it.ID, actor, 1, "reason")
			if tc.firstFailure {
				if !apperr.IsType(err, apperr.TypeUnavailable) || store.Interviews[it.ID].Status != i.StatusCancelled {
					t.Fatal("cleanup failure reverted cancellation")
				}
				rooms.failCleanup = false
				if err := s.CancelInterview(context.Background(), it.ID, actor, store.Interviews[it.ID].Version, "reason"); err != nil {
					t.Fatal(err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if len(store.Messages) != 1 {
				t.Fatal("cleanup retry duplicated cancellation event")
			}
		})
	}
}

func TestGetInterview(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
	}{{"visible", false}, {"denied", true}} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, auth, _, _, it, actor, _ := fixture(t)
			_ = it
			if tc.denied {
				auth.Err = access.ErrDenied
			}
			got, err := s.GetInterview(context.Background(), it.ID, actor)
			if tc.denied {
				if !apperr.IsType(err, apperr.TypeForbidden) {
					t.Fatal(err)
				}
				return
			}
			if err != nil || got == nil {
				t.Fatalf("query failed: %v", err)
			}
		})
	}
}

func TestListInterviewsByApplication(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
	}{{"visible", false}, {"denied", true}} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, auth, _, app, it, actor, _ := fixture(t)
			_ = it
			if tc.denied {
				auth.Err = access.ErrDenied
			}
			got, err := s.ListInterviewsByApplication(context.Background(), app.ID, actor)
			if tc.denied {
				if !apperr.IsType(err, apperr.TypeForbidden) {
					t.Fatal(err)
				}
				return
			}
			if err != nil || got == nil {
				t.Fatalf("query failed: %v", err)
			}
		})
	}
}

func TestCandidateMeetingExcludesEvaluation(t *testing.T) {
	s, _, _, clock, _, meeting, reviewer, _ := fixture(t)
	candidate := uuid.New()
	meeting.Participants = append(meeting.Participants, i.Participant{UserID: candidate, Role: i.RoleCandidate})
	feedback, err := i.NewFeedback(reviewer, 4, "Internal review", clock.Time)
	if err != nil {
		t.Fatal(err)
	}
	meeting.Feedbacks = []i.Feedback{feedback}
	view, err := s.GetInterview(context.Background(), meeting.ID, candidate)
	if err != nil || len(view.Feedbacks) != 0 {
		t.Fatalf("candidate received internal feedback: %v", err)
	}
	original, err := s.GetInterview(context.Background(), meeting.ID, reviewer)
	if err != nil || len(original.Feedbacks) != 1 {
		t.Fatalf("original feedback lost: %v", err)
	}
}
