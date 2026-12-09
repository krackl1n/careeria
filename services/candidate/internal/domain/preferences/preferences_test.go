package preferences

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCompensationValidate(t *testing.T) {
	for _, tc := range []struct {
		name         string
		compensation Compensation
		valid        bool
	}{
		{
			name:  "absent",
			valid: true,
		},
		{
			name: "zero",
			compensation: Compensation{
				Minimum:  Amount{Specified: true},
				Currency: "USD",
				Period:   SalaryPerMonth,
			},
			valid: true,
		},
		{
			name:         "missing currency",
			compensation: Compensation{Minimum: Amount{Specified: true}},
		},
		{
			name: "inverted range",
			compensation: Compensation{
				Minimum: Amount{
					MinorUnits: 100,
					Specified:  true,
				},
				Maximum:  Amount{Specified: true},
				Currency: "USD",
				Period:   SalaryPerMonth,
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.compensation.Validate(); (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
		})
	}
}

func TestReviseCareerPlan(t *testing.T) {
	for _, tc := range []struct {
		name  string
		plan  CareerPlan
		valid bool
	}{
		{
			name: "zero compensation",
			plan: CareerPlan{Compensation: Compensation{
				Minimum:  Amount{Specified: true},
				Currency: "USD",
				Period:   SalaryPerMonth,
			}},
			valid: true,
		},
		{
			name:  "absent compensation",
			valid: true,
		},
		{
			name: "inverted range",
			plan: CareerPlan{Compensation: Compensation{
				Minimum: Amount{
					MinorUnits: 100,
					Specified:  true,
				},
				Maximum:  Amount{Specified: true},
				Currency: "USD",
				Period:   SalaryPerMonth,
			}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			p, err := New(uuid.New(), now)
			if err != nil {
				t.Fatal(err)
			}
			before := *p
			err = p.ReviseCareerPlan(tc.plan, now)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil && !reflect.DeepEqual(before, *p) {
				t.Fatal("failed change mutated preferences")
			}
			if err == nil && p.CareerPlan.Compensation.Minimum != tc.plan.Compensation.Minimum {
				t.Fatal("zero compensation confused with absence")
			}
		})
	}
}

func TestSetCareerGoals(t *testing.T) {
	for _, tc := range []struct {
		name  string
		roles []string
		valid bool
	}{
		{
			"career goal",
			[]string{"Engineer"},
			true,
		},
		{
			"clear",
			nil,
			true,
		},
		{
			"duplicate",
			[]string{
				"Engineer",
				" engineer ",
			},
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			p, err := New(uuid.New(), now)
			if err != nil {
				t.Fatal(err)
			}
			salary := Compensation{
				Minimum: Amount{
					MinorUnits: 150000,
					Specified:  true,
				},
				Currency: "USD",
				Period:   SalaryPerYear,
			}
			if err := p.SetCompensation(salary, now); err != nil {
				t.Fatal(err)
			}
			before := *p
			err = p.SetCareerGoals(tc.roles, []SeniorityLevel{SenioritySenior}, now)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil && !reflect.DeepEqual(before, *p) {
				t.Fatal("failed change mutated goals")
			}
			if p.CareerPlan.Compensation != salary {
				t.Fatal("goal change replaced compensation")
			}
			if err == nil && len(p.CareerPlan.DesiredRoles) != len(tc.roles) {
				t.Fatal("roles lost")
			}
		})
	}
}

func TestSetCompensation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		salary Compensation
		valid  bool
	}{
		{
			"salary",
			Compensation{
				Minimum: Amount{
					MinorUnits: 150000,
					Specified:  true,
				},
				Currency: "USD",
				Period:   SalaryPerYear,
			},
			true,
		},
		{
			"clear",
			Compensation{},
			true,
		},
		{
			"missing currency",
			Compensation{Minimum: Amount{Specified: true}},
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			p, err := New(uuid.New(), now)
			if err != nil {
				t.Fatal(err)
			}
			if err := p.SetCareerGoals([]string{"Engineer"}, []SeniorityLevel{SenioritySenior}, now); err != nil {
				t.Fatal(err)
			}
			before := *p
			err = p.SetCompensation(tc.salary, now)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil && !reflect.DeepEqual(before, *p) {
				t.Fatal("failed change mutated salary")
			}
			if p.CareerPlan.DesiredRoles[0] != "Engineer" {
				t.Fatal("salary change replaced goals")
			}
			if err == nil && p.CareerPlan.Compensation != tc.salary {
				t.Fatal("salary lost")
			}
		})
	}
}

func TestSetWorkingConditions(t *testing.T) {
	for _, tc := range []struct {
		name    string
		formats []WorkFormat
		valid   bool
	}{
		{
			"remote",
			[]WorkFormat{WorkRemote},
			true,
		},
		{
			"clear",
			nil,
			true,
		},
		{
			"invalid",
			[]WorkFormat{"OTHER"},
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			p, err := New(uuid.New(), now)
			if err != nil {
				t.Fatal(err)
			}
			if err := p.SetCareerGoals([]string{"Engineer"}, nil, now); err != nil {
				t.Fatal(err)
			}
			before := *p
			err = p.SetWorkingConditions([]EmploymentType{EmploymentFullTime}, tc.formats, []string{"Moscow"}, RelocationUnspecified, now)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil && !reflect.DeepEqual(before, *p) {
				t.Fatal("failed change mutated conditions")
			}
			if p.CareerPlan.DesiredRoles[0] != "Engineer" {
				t.Fatal("working conditions replaced goals")
			}
		})
	}
}
