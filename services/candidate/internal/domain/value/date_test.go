package value

import (
	"testing"
	"time"
)

func TestDates(t *testing.T) {
	start := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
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
			"valid range",
			start,
			start.AddDate(1, 0, 0),
			true,
		},
		{
			"inverted range",
			start,
			start.AddDate(-1, 0, 0),
			false,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := Dates(tt.start, tt.end); (err == nil) != tt.valid {
				t.Fatalf("unexpected date range: %v", err)
			}
		})
	}
}
