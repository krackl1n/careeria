package pgutil

import (
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
)

func Amount(a preferences.Amount) *int64 {
	if !a.Specified {
		return nil
	}
	return &a.MinorUnits
}

func Relocation(v *bool) preferences.Relocation {
	if v == nil {
		return preferences.RelocationUnspecified
	}
	if *v {
		return preferences.RelocationAllowed
	}
	return preferences.RelocationNotAllowed
}

func RelocationValue(v preferences.Relocation) *bool {
	if v == preferences.RelocationUnspecified {
		return nil
	}
	willing := v == preferences.RelocationAllowed
	return &willing
}
