package education

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestEducationAllowsMissingDatesAndRejectsInversion(t *testing.T) {
	now := time.Now()
	a, err := New(uuid.New(), uuid.New(), Studies{Institution: "University"}, now)
	if err != nil {
		t.Fatal(err)
	}

	start, end := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC), time.Date(2023, time.January, 1, 0, 0, 0, 0, time.UTC)
	if err := a.ReviseStudies(Studies{
		Institution: "University",
		StartedOn:   start,
		EndedOn:     end,
	}, now); err == nil {
		t.Fatal("inverted education dates accepted")
	}

	if a.Version != 1 {
		t.Fatal("failed update changed version")
	}
}

func TestEducationCompletionDoesNotRequireQualification(t *testing.T) {
	now := time.Now()
	start := time.Date(2020, time.September, 1, 0, 0, 0, 0, time.UTC)
	a, err := New(uuid.New(), uuid.New(), Studies{
		Institution: "University",
		StartedOn:   start,
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	end := time.Date(2024, time.June, 1, 0, 0, 0, 0, time.UTC)
	if err := a.Complete(end, now); err != nil {
		t.Fatal(err)
	}

	if a.Studies.EndedOn.IsZero() || a.Studies.Degree != "" {
		t.Fatal("completion fabricated a qualification")
	}

	if err := a.ResumeStudies(now); err != nil {
		t.Fatal(err)
	}

	if !a.Studies.EndedOn.IsZero() {
		t.Fatal("resumed studies retain their end date")
	}
}
