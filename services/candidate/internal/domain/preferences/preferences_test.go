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
	if err := a.ReviseCareerPlan(CareerPlan{Compensation: Compensation{Minimum: &zero}}, now); err == nil {
		t.Fatal("accepted missing currency")
	}

	if err := a.ReviseCareerPlan(CareerPlan{Compensation: Compensation{
		Minimum:  &max,
		Maximum:  &zero,
		Currency: "USD",
		Period:   "MONTH",
	}}, now); err == nil {
		t.Fatal("accepted inverted range")
	}

	if err := a.ReviseCareerPlan(CareerPlan{Compensation: Compensation{
		Minimum:  &zero,
		Currency: "USD",
		Period:   "MONTH",
	}}, now); err != nil {
		t.Fatal(err)
	}

	s := (*a)
	if s.CareerPlan.Compensation.Minimum == nil || *s.CareerPlan.Compensation.Minimum != 0 {
		t.Fatal("zero confused with absence")
	}
}

func TestCareerChangesPreserveIndependentPreferences(t *testing.T) {
	now := time.Now()
	a, err := New(uuid.New(), now)
	if err != nil {
		t.Fatal(err)
	}

	if err := a.SetCareerGoals([]string{"Engineer"}, []string{SenioritySenior}, now); err != nil {
		t.Fatal(err)
	}

	minimum := Amount(150000)
	if err := a.SetCompensation(Compensation{
		Minimum:  &minimum,
		Currency: "USD",
		Period:   SalaryPerYear,
	}, now); err != nil {
		t.Fatal(err)
	}

	if a.CareerPlan.DesiredRoles[0] != "Engineer" || a.CareerPlan.SeniorityLevels[0] != SenioritySenior {
		t.Fatal("salary change replaced career goals")
	}

	before := a.Version
	if err := a.SetCareerGoals([]string{"Engineer", " engineer "}, nil, now); err == nil {
		t.Fatal("duplicate roles accepted")
	}

	if a.Version != before {
		t.Fatal("rejected career goals changed revision")
	}

	if err := a.SetWorkingConditions([]string{EmploymentFullTime}, []string{WorkRemote}, []string{"Moscow"}, nil, now); err != nil {
		t.Fatal(err)
	}

	minimum = 0
	if *a.CareerPlan.Compensation.Minimum != 150000 {
		t.Fatal("compensation aliases the caller's value")
	}
}
