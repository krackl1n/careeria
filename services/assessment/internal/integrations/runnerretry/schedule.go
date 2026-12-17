package runnerretry

import (
	"time"

	"github.com/krackl1n/careeria/retry"
)

type Schedule struct{ Backoff retry.Backoff }

func (s Schedule) Next(attempt int, now time.Time) time.Time {
	if s.Backoff == nil {
		return now
	}
	delay := s.Backoff(attempt)
	if delay < 0 {
		delay = 0
	}
	return now.Add(delay).UTC()
}
