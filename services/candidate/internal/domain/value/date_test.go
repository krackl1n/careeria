package value

import (
	"testing"
	"time"
)

func TestCalendarDates(t *testing.T) {
	for _, d := range []Date{{2025, time.February, 29}, {2024, time.April, 31}, {0, time.January, 1}} {
		if err := d.Validate(); err == nil {
			t.Fatalf("invalid date accepted: %+v", d)
		}
	}

	start, end := Date{2024, time.February, 29}, Date{2023, time.January, 1}
	if start.Validate() != nil || Dates(&start, &end) == nil {
		t.Fatal("date/range validation")
	}
}
