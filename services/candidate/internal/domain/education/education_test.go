package education

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func TestEducationAllowsMissingDatesAndRejectsInversion(t *testing.T) {
	now := time.Now()
	a, err := New(uuid.New(), uuid.New(), Details{Institution: "University"}, now)
	if err != nil {
		t.Fatal(err)
	}
	start, end := value.Date{Year: 2024, Month: time.January, Day: 1}, value.Date{Year: 2023, Month: time.January, Day: 1}
	if err := a.Update(1, Details{Institution: "University", StartedOn: &start, EndedOn: &end}, now); err == nil {
		t.Fatal("inverted education dates accepted")
	}
	if a.Snapshot().Version != 1 {
		t.Fatal("failed update changed version")
	}
}
