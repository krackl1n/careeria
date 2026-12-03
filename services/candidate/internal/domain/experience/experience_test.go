package experience

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func TestExperienceDateRangeAndCopy(t *testing.T) {
	now := time.Now()
	start := value.Date{Year: 2024, Month: time.January, Day: 1}
	end := value.Date{Year: 2023, Month: time.January, Day: 1}
	details := Details{CompanyName: "Company", Title: "Engineer", StartedOn: start, EndedOn: &end}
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
	if err := a.Update(1, details, now); err != nil {
		t.Fatal(err)
	}
	end.Year = 2000
	if a.Snapshot().Details.EndedOn.Year != 2025 {
		t.Fatal("input alias changes stored dates")
	}
}
