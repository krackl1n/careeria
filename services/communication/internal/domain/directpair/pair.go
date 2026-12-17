package directpair

import (
	"bytes"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
)

type Pair struct {
	Low  uuid.UUID
	High uuid.UUID
}

func New(first, second uuid.UUID) (Pair, error) {
	if first == uuid.Nil || second == uuid.Nil || first == second {
		return Pair{}, fmt.Errorf("%w: direct conversation requires two different identities", domain.ErrInvalid)
	}

	if bytes.Compare(first[:], second[:]) > 0 {
		first, second = second, first
	}

	return Pair{Low: first, High: second}, nil
}

func (p Pair) Contains(id uuid.UUID) bool {
	return id == p.Low || id == p.High
}
