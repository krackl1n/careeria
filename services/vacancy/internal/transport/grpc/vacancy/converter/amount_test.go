package converter

import (
	"testing"

	"github.com/krackl1n/careeria/apperr"
)

func TestAmount(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value string
		valid bool
		want  int64
	}{
		{
			"zero",
			"0.00",
			true,
			0,
		},
		{
			"decimal",
			"123.45",
			true,
			12345,
		},
		{
			"negative",
			"-1.00",
			false,
			0,
		},
		{
			"extra precision",
			"1.234",
			false,
			0,
		},
		{
			"overflow",
			"10000000000000000",
			false,
			0,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := amount(&tc.value)
			if !tc.valid {
				if !apperr.IsType(err, apperr.TypeInvalidArgument) {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err != nil || got == nil || int64(*got) != tc.want {
				t.Fatalf("amount=%v, error=%v", got, err)
			}
		})
	}
}
