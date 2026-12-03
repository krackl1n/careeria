package converter

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
)

var amountPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,15})([.][0-9]{1,2})?$`)

func amount(raw *string) (*preferences.Amount, error) {
	if raw == nil {
		return nil, nil
	}

	if !amountPattern.MatchString(*raw) {
		return nil, domain.ErrInvalid
	}

	whole, fraction, _ := strings.Cut(*raw, ".")
	integer, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return nil, domain.ErrInvalid
	}

	fraction += "00"
	cents, err := strconv.ParseInt(fraction[:2], 10, 64)
	if err != nil {
		return nil, domain.ErrInvalid
	}

	v := preferences.Amount(integer*100 + cents)
	return &v, nil
}

func money(v *preferences.Amount) *string {
	if v == nil {
		return nil
	}

	s := fmt.Sprintf("%d.%02d", int64(*v)/100, int64(*v)%100)
	return &s
}
