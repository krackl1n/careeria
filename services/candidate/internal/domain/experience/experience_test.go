package experience

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestExperienceDateRangeAndCopy(t *testing.T) {
	now := time.Now()
	start := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2023, time.January, 1, 0, 0, 0, 0, time.UTC)
	details := Employment{
		CompanyName: "Company",
		Title:       "Engineer",
		StartedOn:   start,
		EndedOn:     end,
	}
	if _, err := New(uuid.New(), uuid.New(), details, now); err == nil {
		t.Fatal("inverted dates accepted")
	}

	details.EndedOn = time.Time{}
	a, err := New(uuid.New(), uuid.New(), details, now)
	if err != nil {
		t.Fatal(err)
	}

	end = end.AddDate(2, 0, 0)
	details.EndedOn = end
	if err := a.CorrectEmployment(details, now); err != nil {
		t.Fatal(err)
	}

	end = end.AddDate(-25, 0, 0)
	if a.Employment.EndedOn.Year() != 2025 {
		t.Fatal("input alias changes stored dates")
	}
}

func TestEmploymentCompletionAndContinuation(t *testing.T) {
	now := time.Now()
	start := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	a, err := New(uuid.New(), uuid.New(), Employment{
		CompanyName: "Company",
		Title:       "Engineer",
		StartedOn:   start,
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	before := (*a)
	early := time.Date(2023, time.January, 1, 0, 0, 0, 0, time.UTC)
	if err := a.Finish(early, now); err == nil {
		t.Fatal("employment ended before it started")
	}

	if a.Version != before.Version || !a.Employment.EndedOn.IsZero() {
		t.Fatal("rejected completion mutated employment")
	}

	end := time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)
	if err := a.Finish(end, now); err != nil {
		t.Fatal(err)
	}

	if a.Employment.EndedOn.IsZero() {
		t.Fatal("completed employment remains current")
	}

	if err := a.Continue(now); err != nil {
		t.Fatal(err)
	}

	if !a.Employment.EndedOn.IsZero() {
		t.Fatal("continued employment still has an end date")
	}

	if err := a.ChangeRole("Lead Engineer", "Responsibilities", now); err != nil {
		t.Fatal(err)
	}

	if a.Employment.Title != "Lead Engineer" {
		t.Fatal("role not changed")
	}
}
