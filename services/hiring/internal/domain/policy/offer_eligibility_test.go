package policy

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
)

func TestCanInitiateOffer(t *testing.T) {
	for _, tc := range []struct {
		name                                          string
		foreign, observer, missingFeedback, scheduled bool
		want                                          error
	}{
		{name: "valid"},
		{name: "foreign interview", foreign: true, want: ErrMissingCompletedInterview},
		{name: "observer feedback", observer: true, want: ErrMissingCompletedInterview},
		{name: "missing feedback", missingFeedback: true, want: ErrMissingCompletedInterview},
		{name: "scheduled", scheduled: true, want: ErrMissingCompletedInterview},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			actor := uuid.New()
			app, err := application.New(uuid.New(), uuid.New(), uuid.New(), actor, now)
			if err != nil {
				t.Fatal(err)
			}
			if err := app.ChangeStage(application.StageScreening, actor, "", now); err != nil {
				t.Fatal(err)
			}
			if err := app.MarkInterview(actor, "", now); err != nil {
				t.Fatal(err)
			}
			id := app.ID
			if tc.foreign {
				id = uuid.New()
			}
			it, err := interview.Schedule(
				uuid.New(),
				id,
				interview.TypeTechnical,
				interview.FormatOnsite,
				now,
				now.Add(time.Hour),
				[]interview.Participant{{UserID: actor, Role: interview.RoleInterviewer}},
				"Office",
				now,
			)
			if err != nil {
				t.Fatal(err)
			}
			if !tc.missingFeedback {
				fb, err := interview.NewFeedback(actor, 4, "good", now)
				if err != nil {
					t.Fatal(err)
				}
				if err := it.SubmitFeedback(fb, now); err != nil {
					t.Fatal(err)
				}
			}
			if !tc.scheduled {
				if err := it.Complete(now); err != nil {
					t.Fatal(err)
				}
			}
			if tc.observer {
				it.Participants[0].Role = interview.RoleObserver
			}
			err = NewOfferEligibilityPolicy().CanInitiateOffer(app, []*interview.Interview{it})
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
		})
	}
}
