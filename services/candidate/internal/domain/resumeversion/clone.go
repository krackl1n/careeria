package resumeversion

import (
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func cloneState(s State) State {
	s.FileID = value.Clone(s.FileID)
	s.Verified = value.Clone(s.Verified)
	s.ReadyAt = value.Clone(s.ReadyAt)
	return s
}
