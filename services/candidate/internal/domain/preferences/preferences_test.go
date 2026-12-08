package preferences

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCompensationPresenceAndRange(t *testing.T) {
	now := time.Now()
	a, _ := New(uuid.New(), now)
	zero := Amount{
		MinorUnits: 0,
		Specified:  true,
	}
	max := Amount{
		MinorUnits: 100,
		Specified:  true,
	}
	if err := a.ReviseCareerPlan(CareerPlan{Compensation: Compensation{Minimum: zero}}, now); err == nil {
		t.Fatal("accepted missing currency")
	}

	if err := a.ReviseCareerPlan(CareerPlan{Compensation: Compensation{
		Minimum:  max,
		Maximum:  zero,
		Currency: "USD",
		Period:   "MONTH",
	}}, now); err == nil {
		t.Fatal("accepted inverted range")
	}

	if err := a.ReviseCareerPlan(CareerPlan{Compensation: Compensation{
		Minimum:  zero,
		Currency: "USD",
		Period:   "MONTH",
	}}, now); err != nil {
		t.Fatal(err)
	}

	s := (*a)
	if !s.CareerPlan.Compensation.Minimum.Specified || s.CareerPlan.Compensation.Minimum.MinorUnits != 0 {
		t.Fatal("zero confused with absence")
	}
}

func TestCareerChangesPreserveIndependentPreferences(t *testing.T) {
	now := time.Now()
	a, err := New(uuid.New(), now)
	if err != nil {
		t.Fatal(err)
	}

	if err := a.SetCareerGoals([]string{"Engineer"}, []SeniorityLevel{SenioritySenior}, now); err != nil {
		t.Fatal(err)
	}

	minimum := Amount{
		MinorUnits: 150000,
		Specified:  true,
	}
	if err := a.SetCompensation(Compensation{
		Minimum:  minimum,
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

	if err := a.SetWorkingConditions([]EmploymentType{EmploymentFullTime}, []WorkFormat{WorkRemote}, []string{"Moscow"}, RelocationUnspecified, now); err != nil {
		t.Fatal(err)
	}

	minimum.MinorUnits = 0
	if a.CareerPlan.Compensation.Minimum.MinorUnits != 150000 {
		t.Fatal("compensation aliases the caller's value")
	}
}
