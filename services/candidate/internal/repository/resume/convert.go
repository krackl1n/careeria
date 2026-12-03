package resume

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
)

func toDomain(m row) (*domain.Resume, error) { s := m.State; ; return domain.FromState(s) }
