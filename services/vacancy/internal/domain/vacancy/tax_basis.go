package vacancy

import "fmt"

type TaxBasis string

const (
	TaxGross TaxBasis = "GROSS"
	TaxNet   TaxBasis = "NET"
)

var taxBases = map[TaxBasis]struct{}{
	"":       {},
	TaxGross: {},
	TaxNet:   {},
}

func (v TaxBasis) Validate() error {
	if _, ok := taxBases[v]; !ok {
		return fmt.Errorf("%w: unknown tax basis %q", ErrInvalidDetails, v)
	}
	return nil
}
