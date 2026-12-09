package education

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNew(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name  string
		start time.Time
		end   time.Time
		valid bool
	}{
		{
			"missing dates",
			time.Time{},
			time.Time{},
			true,
		},
		{
			"ongoing",
			start,
			time.Time{},
			true,
		},
		{
			"completed",
			start,
			start.AddDate(1, 0, 0),
			true,
		},
		{
			"inverted",
			start,
			start.AddDate(-1, 0, 0),
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := Studies{
				Institution: "University",
				StartedOn:   tc.start,
				EndedOn:     tc.end,
			}
			a, err := New(uuid.New(), uuid.New(), d, time.Now())
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if tc.valid && (a.Version != 1 || !a.Studies.EndedOn.Equal(tc.end)) {
				t.Fatal("construction lost date or version")
			}
		})
	}
}

func TestReviseStudies(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name  string
		end   time.Time
		valid bool
	}{
		{
			"valid",
			start.AddDate(1, 0, 0),
			true,
		},
		{
			"ongoing",
			time.Time{},
			true,
		},
		{
			"inverted",
			start.AddDate(-1, 0, 0),
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			a, err := New(uuid.New(), uuid.New(), Studies{
				Institution: "University",
				StartedOn:   start,
			}, now)
			if err != nil {
				t.Fatal(err)
			}
			before := *a
			d := a.Studies
			d.EndedOn = tc.end
			err = a.ReviseStudies(d, now)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil && !reflect.DeepEqual(before, *a) {
				t.Fatal("rejected change mutated aggregate")
			}
			if err == nil && !a.Studies.EndedOn.Equal(tc.end) {
				t.Fatal("end date lost")
			}
		})
	}
}

func TestResumeStudies(t *testing.T) {
	for _, tc := range []struct {
		name      string
		completed bool
	}{
		{
			"completed",
			true,
		},
		{
			"ongoing",
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			d := Studies{
				Institution: "University",
				StartedOn:   time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
			}
			if tc.completed {
				d.EndedOn = d.StartedOn.AddDate(1, 0, 0)
			}
			a, err := New(uuid.New(), uuid.New(), d, now)
			if err != nil {
				t.Fatal(err)
			}
			if err := a.ResumeStudies(now); err != nil {
				t.Fatal(err)
			}
			if !a.Studies.EndedOn.IsZero() {
				t.Fatal("continuation retained end date")
			}
		})
	}
}
