package resume

import (
	"time"
)

// Delete requires the use case to clear primary preference and enqueue cleanup atomically.
func (a *Resume) Delete(expected int64, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	if a.state.Lifecycle == Deleted {
		return nil
	}
	a.state.Lifecycle = Deleted
	a.state.ActiveVersionID = nil
	a.state.Advance(now)
	return nil
}
