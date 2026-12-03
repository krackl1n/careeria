package resume

import (
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func (a *Resume) Rename(expected int64, title string, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	if a.state.Lifecycle != Active {
		return domain.ErrState
	}
	if !value.Text(title, 200) {
		return domain.ErrInvalid
	}
	a.state.Title = title
	a.state.Advance(now)
	return nil
}
