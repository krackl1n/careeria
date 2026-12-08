package converter

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
)

var amountPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,15})([.][0-9]{1,2})?$`)

func amount(raw *string) (preferences.Amount, error) {
	if raw == nil {
		return preferences.Amount{}, nil
	}

	if !amountPattern.MatchString(*raw) {
		return preferences.Amount{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	whole, fraction, _ := strings.Cut(*raw, ".")
	integer, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return preferences.Amount{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	fraction += "00"
	cents, err := strconv.ParseInt(fraction[:2], 10, 64)
	if err != nil {
		return preferences.Amount{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	return preferences.Amount{
		MinorUnits: integer*100 + cents,
		Specified:  true,
	}, nil
}

func money(v preferences.Amount) *string {
	if !v.Specified {
		return nil
	}

	s := fmt.Sprintf("%d.%02d", v.MinorUnits/100, v.MinorUnits%100)
	return &s
}
