package experience

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func TestExperienceDateRangeAndCopy(t *testing.T) {
	now := time.Now()
	start := value.Date{
		Year:  2024,
		Month: time.January,
		Day:   1,
	}
	end := value.Date{
		Year:  2023,
		Month: time.January,
		Day:   1,
	}
	details := Employment{
		CompanyName: "Company",
		Title:       "Engineer",
		StartedOn:   start,
		EndedOn:     &end,
	}
	if _, err := New(uuid.New(), uuid.New(), details, now); err == nil {
		t.Fatal("inverted dates accepted")
	}

	details.EndedOn = nil
	a, err := New(uuid.New(), uuid.New(), details, now)
	if err != nil {
		t.Fatal(err)
	}

	end.Year = 2025
	details.EndedOn = &end
	if err := a.CorrectEmployment(details, now); err != nil {
		t.Fatal(err)
	}

	end.Year = 2000
	if a.Employment.EndedOn.Year != 2025 {
		t.Fatal("input alias changes stored dates")
	}
}

func TestEmploymentCompletionAndContinuation(t *testing.T) {
	now := time.Now()
	start := value.Date{
		Year:  2024,
		Month: time.January,
		Day:   1,
	}
	a, err := New(uuid.New(), uuid.New(), Employment{
		CompanyName: "Company",
		Title:       "Engineer",
		StartedOn:   start,
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	before := (*a)
	early := value.Date{
		Year:  2023,
		Month: time.January,
		Day:   1,
	}
	if err := a.Finish(early, now); err == nil {
		t.Fatal("employment ended before it started")
	}

	if a.Version != before.Version || a.Employment.EndedOn != nil {
		t.Fatal("rejected completion mutated employment")
	}

	end := value.Date{
		Year:  2025,
		Month: time.January,
		Day:   1,
	}
	if err := a.Finish(end, now); err != nil {
		t.Fatal(err)
	}

	if a.Employment.EndedOn == nil {
		t.Fatal("completed employment remains current")
	}

	if err := a.Continue(now); err != nil {
		t.Fatal(err)
	}

	if a.Employment.EndedOn != nil {
		t.Fatal("continued employment still has an end date")
	}

	if err := a.ChangeRole("Lead Engineer", "Responsibilities", now); err != nil {
		t.Fatal(err)
	}

	if a.Employment.Title != "Lead Engineer" {
		t.Fatal("role not changed")
	}
}
