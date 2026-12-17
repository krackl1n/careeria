package interview

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestParticipantSchedule(t *testing.T) {
	actor := uuid.New()
	item := Interview{ID: uuid.New(), Participants: []Participant{{UserID: actor}}, Feedbacks: []Feedback{{}}, MeetingRoomURL: "private", ScheduledStartTime: time.Now()}
	for _, tc := range []struct {
		name    string
		user    uuid.UUID
		visible bool
	}{
		{"participant", actor, true},
		{"other", uuid.New(), false},
		{"empty", uuid.Nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := item.ParticipantSchedule(tc.user)
			if (got != nil) != tc.visible {
				t.Fatal("incorrect visibility")
			}
			if got != nil && (got.ID != item.ID || got.ScheduledStartTime != item.ScheduledStartTime || len(got.Participants) > 0 || len(got.Feedbacks) > 0 || got.MeetingRoomURL != "") {
				t.Fatal("unexpected participant schedule")
			}
		})
	}
}
