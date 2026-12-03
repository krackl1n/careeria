package preferences

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCompensationPresenceAndRange(t *testing.T) {
	now := time.Now()
	a, _ := New(uuid.New(), now)
	zero := Amount(0)
	max := Amount(100)
	if err := a.Replace(1, Details{Compensation: Compensation{Minimum: &zero}}, now); err == nil {
		t.Fatal("accepted missing currency")
	}
	if err := a.Replace(1, Details{Compensation: Compensation{Minimum: &max, Maximum: &zero, Currency: "USD", Period: "MONTH"}}, now); err == nil {
		t.Fatal("accepted inverted range")
	}
	if err := a.Replace(1, Details{Compensation: Compensation{Minimum: &zero, Currency: "USD", Period: "MONTH"}}, now); err != nil {
		t.Fatal(err)
	}
	s := a.Snapshot()
	if s.Details.Compensation.Minimum == nil || *s.Details.Compensation.Minimum != 0 {
		t.Fatal("zero confused with absence")
	}
}
