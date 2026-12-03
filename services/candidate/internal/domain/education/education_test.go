package education

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func TestEducationAllowsMissingDatesAndRejectsInversion(t *testing.T) {
	now := time.Now()
	a, err := New(uuid.New(), uuid.New(), Studies{Institution: "University"}, now)
	if err != nil {
		t.Fatal(err)
	}

	start, end := value.Date{
		Year:  2024,
		Month: time.January,
		Day:   1,
	}, value.Date{
		Year:  2023,
		Month: time.January,
		Day:   1,
	}
	if err := a.ReviseStudies(Studies{
		Institution: "University",
		StartedOn:   &start,
		EndedOn:     &end,
	}, now); err == nil {
		t.Fatal("inverted education dates accepted")
	}

	if a.Version != 1 {
		t.Fatal("failed update changed version")
	}
}

func TestEducationCompletionDoesNotRequireQualification(t *testing.T) {
	now := time.Now()
	start := value.Date{
		Year:  2020,
		Month: time.September,
		Day:   1,
	}
	a, err := New(uuid.New(), uuid.New(), Studies{
		Institution: "University",
		StartedOn:   &start,
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	end := value.Date{
		Year:  2024,
		Month: time.June,
		Day:   1,
	}
	if err := a.Complete(end, now); err != nil {
		t.Fatal(err)
	}

	if a.Studies.EndedOn == nil || a.Studies.Degree != "" {
		t.Fatal("completion fabricated a qualification")
	}

	if err := a.ResumeStudies(now); err != nil {
		t.Fatal(err)
	}

	if a.Studies.EndedOn != nil {
		t.Fatal("resumed studies retain their end date")
	}
}
