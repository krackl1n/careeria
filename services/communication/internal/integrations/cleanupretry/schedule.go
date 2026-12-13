package cleanupretry

import (
	"fmt"
	"time"

	"github.com/krackl1n/careeria/retry"
)

type Config struct {
	InitialDelay time.Duration
	MaxDelay     time.Duration
}

func (c Config) Validate() error {
	if c.InitialDelay <= 0 || c.MaxDelay < c.InitialDelay {
		return fmt.Errorf("cleanup retry delays must be positive and ordered")
	}

	return nil
}

type Schedule struct{ backoff retry.Backoff }

func New(config Config) (*Schedule, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	return &Schedule{backoff: retry.Exponential(config.InitialDelay, config.MaxDelay)}, nil
}

func (s *Schedule) Next(attempt int, now time.Time) time.Time {
	return now.Add(s.backoff(attempt + 1))
}
