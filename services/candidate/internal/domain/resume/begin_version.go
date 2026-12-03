package resume

import (
	"math"
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

// BeginVersion reserves the next ordinal without loading the version history.
// The use case reads lastOrdinal and persists the Resume CAS and new Version
// in one transaction. A concurrent reservation must retry after a CAS conflict.
func (a *Resume) BeginVersion(expected int64, lastOrdinal int32, now time.Time) (int32, error) {
	if err := a.state.Check(expected, now); err != nil {
		return 0, err
	}
	if a.state.Lifecycle != Active {
		return 0, domain.ErrState
	}
	if lastOrdinal < 0 || lastOrdinal == math.MaxInt32 {
		return 0, domain.ErrInvalid
	}
	a.state.Advance(now)
	return lastOrdinal + 1, nil
}
