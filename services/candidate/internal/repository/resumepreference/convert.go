package resumepreference

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
)

func toDomain(m row) (*domain.Preference, error) { s := m.State; ; return domain.FromState(s) }
