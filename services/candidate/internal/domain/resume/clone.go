package resume

import (
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func cloneState(s State) State { s.ActiveVersionID = value.Clone(s.ActiveVersionID); return s }
