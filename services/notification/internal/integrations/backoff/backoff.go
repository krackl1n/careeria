package backoff

import (
	"time"

	"github.com/krackl1n/careeria/retry"
)

type Policy struct{ delay retry.Backoff }

func New(base, max time.Duration) Policy         { return Policy{delay: retry.Exponential(base, max)} }
func (p Policy) Delay(attempt int) time.Duration { return p.delay(attempt) }
