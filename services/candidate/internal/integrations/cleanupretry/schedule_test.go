package cleanupretry

import (
	"testing"
	"time"
)

func TestNext(t *testing.T) {
	schedule, err := New(Config{
		InitialDelay: time.Second,
		MaxDelay:     8 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name    string
		attempt int
		delay   time.Duration
	}{
		{
			"first",
			1,
			2 * time.Second,
		},
		{
			"second",
			2,
			4 * time.Second,
		},
		{
			"cap",
			3,
			8 * time.Second,
		},
		{
			"after cap",
			100,
			8 * time.Second,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := schedule.Next(tc.attempt, now); !got.Equal(now.Add(tc.delay)) {
				t.Fatalf("next=%v, want delay %v", got, tc.delay)
			}
		})
	}
}
