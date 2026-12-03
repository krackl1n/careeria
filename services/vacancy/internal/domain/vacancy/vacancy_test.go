package vacancy

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

var start = time.Date(2026, 11, 27, 11, 0, 0, 0, time.UTC)

func publishableDetails() JobDescription {
	return JobDescription{
		Title:       "Инженер",
		Description: strings.Repeat("я", 50),
		WorkFormat:  WorkRemote,
		Skills: []SkillRequirement{{
			Key:         " Go ",
			DisplayName: " Go ",
		}},
	}
}

func draft(t *testing.T, details JobDescription) *Vacancy {
	t.Helper()
	v, err := NewDraft(uuid.New(), uuid.New(), uuid.New(), details, start)
	if err != nil {
		t.Fatal(err)
	}

	return v
}

func TestLifecycle(t *testing.T) {
	v := draft(t, publishableDetails())
	original := (*v)
	if original.Status != StatusDraft || original.Version != 1 || !original.PublishedAt.IsZero() {
		t.Fatalf("unexpected draft: %+v", original)
	}

	type action func(*Vacancy, time.Time) error
	actions := []struct {
		name string
		run  action
		from Status
		to   Status
	}{
		{"publish", (*Vacancy).Publish, StatusDraft, StatusPublished},
		{"archive", (*Vacancy).Archive, StatusPublished, StatusArchived},
		{"restore", (*Vacancy).Reactivate, StatusArchived, StatusPublished},
		{"close", (*Vacancy).Close, StatusPublished, StatusClosed},
	}
	checkRejections := func() {
		t.Helper()
		before := (*v)
		for _, a := range actions {

			if a.from != before.Status {
				if err := a.run(v, before.UpdatedAt); !errors.Is(err, ErrInvalidTransition) {
					t.Fatalf("%s from %s: %v", a.name, before.Status, err)
				}
			}
		}

		if !reflect.DeepEqual((*v), before) {
			t.Fatal("rejected transition mutated the vacancy")
		}
	}

	for i, a := range actions {
		checkRejections()
		version := int64(i + 1)
		now := start.Add(time.Duration(version) * time.Hour)
		if err := a.run(v, now); err != nil {
			t.Fatal(err)
		}

		s := (*v)
		if s.Version != version+1 || s.Status != a.to || !s.UpdatedAt.Equal(now) ||
			s.CreatedAt != start || s.ID != original.ID || s.CompanyID != original.CompanyID || s.AuthorID != original.AuthorID {
			t.Fatalf("unexpected state after %s: %+v", a.name, s)
		}
	}

	checkRejections()
	s := (*v)
	if !s.FirstPublishedAt.Equal(start.Add(time.Hour)) || !s.PublishedAt.Equal(start.Add(3*time.Hour)) ||
		!s.ClosedAt.Equal(start.Add(4*time.Hour)) {
		t.Fatalf("unexpected publication history: %+v", s)
	}

	if err := v.ReviseDescription(s.JobDescription, s.ClosedAt); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("update closed vacancy: %v", err)
	}
}

func TestPublicationPolicyAndAtomicEdit(t *testing.T) {
	complete := publishableDetails()
	for _, tc := range []struct {
		name string
		edit func(*JobDescription)
	}{
		{"short title", func(d *JobDescription) { d.Title = " тест " }},
		{"short description", func(d *JobDescription) { d.Description = " " + strings.Repeat("я", 49) + " " }},
		{"no skills", func(d *JobDescription) { d.Skills = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			incomplete := complete
			tc.edit(&incomplete)
			v := draft(t, incomplete)
			if err := v.Publish(start); !errors.Is(err, ErrNotPublishable) {
				t.Fatalf("publish incomplete draft: %v", err)
			}

			if err := v.ReviseDescription(complete, start); err != nil {
				t.Fatal(err)
			}

			if err := v.Publish(start); err != nil {
				t.Fatal(err)
			}

			published := (*v)
			if err := v.ReviseDescription(incomplete, start); !errors.Is(err, ErrNotPublishable) {
				t.Fatalf("edit published vacancy: %v", err)
			}

			if !reflect.DeepEqual(published, (*v)) {
				t.Fatal("failed edit changed published content")
			}

			edited := complete
			edited.Title = "Аналитик"
			if err := v.ReviseDescription(edited, start); err != nil {
				t.Fatal(err)
			}

			if err := v.Archive(start); err != nil {
				t.Fatal(err)
			}

			if err := v.ReviseDescription(incomplete, start); err != nil {
				t.Fatal(err)
			}

			archived := (*v)
			if err := v.Reactivate(start); !errors.Is(err, ErrNotPublishable) {
				t.Fatalf("restore incomplete archive: %v", err)
			}

			if !reflect.DeepEqual(archived, (*v)) {
				t.Fatal("failed restoration changed archive")
			}
		})
	}
}

func TestSkillsAndValuesAreOwnedByVacancy(t *testing.T) {
	d := publishableDetails()
	location := "Москва"
	minimum := Amount(0)
	d.Location = &location
	d.Compensation = &Compensation{
		Minimum:  &minimum,
		Currency: "RUB",
		Period:   "MONTH",
	}
	v := draft(t, d)
	d.Skills[0].Key = "different"
	location = "Казань"
	minimum = 100

	s := (*v)
	if s.JobDescription.Skills[0] != (SkillRequirement{"go", "Go"}) || *s.JobDescription.Location != "Москва" ||
		*s.JobDescription.Compensation.Minimum != 0 || s.JobDescription.Compensation.Maximum != nil {
		t.Fatal("aggregate aliased inputs or lost the distinction between zero and absent")
	}

	invalid := publishableDetails()
	invalid.Skills = append(invalid.Skills, SkillRequirement{
		Key:         " GO",
		DisplayName: "Golang",
	})
	extra := Amount(200)
	invalid.Compensation = &Compensation{
		Minimum:  &extra,
		Currency: "RUB",
		Period:   "MONTH",
	}
	if err := v.ReviseDescription(invalid, start); !errors.Is(err, ErrInvalidDetails) {
		t.Fatalf("duplicate normalized skill: %v", err)
	}

	if got := (*v); got.Version != 1 || len(got.JobDescription.Skills) != 1 || *got.JobDescription.Compensation.Minimum != 0 {
		t.Fatal("rejected edit changed the vacancy")
	}
}

func TestCompensation(t *testing.T) {
	zero, one, limit := Amount(0), Amount(1), maxAmount
	negative, overflow := Amount(-1), maxAmount+1
	for _, tc := range []struct {
		name  string
		c     Compensation
		valid bool
	}{
		{"undisclosed", Compensation{}, true},
		{"only upper bound", Compensation{
			Maximum:  &limit,
			Currency: "EUR",
			Period:   "MONTH",
			TaxBasis: TaxGross,
		}, true},
		{"exact zero", Compensation{
			Minimum:  &zero,
			Maximum:  &zero,
			Currency: "RUB",
			Period:   "HOUR",
			TaxBasis: TaxNet,
		}, true},
		{"negative", Compensation{
			Minimum:  &negative,
			Currency: "USD",
			Period:   "YEAR",
		}, false},
		{"over precision limit", Compensation{
			Maximum:  &overflow,
			Currency: "USD",
			Period:   "YEAR",
		}, false},
		{"inverted range", Compensation{
			Minimum:  &one,
			Maximum:  &zero,
			Currency: "EUR",
			Period:   "MONTH",
		}, false},
		{"missing currency", Compensation{
			Minimum: &zero,
			Period:  "MONTH",
		}, false},
		{"missing period", Compensation{
			Minimum:  &zero,
			Currency: "EUR",
		}, false},
		{"invalid currency", Compensation{Currency: "usd"}, false},
		{"invalid tax basis", Compensation{TaxBasis: "OTHER"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := publishableDetails()
			d.Compensation = &tc.c
			_, err := NewDraft(uuid.New(), uuid.New(), uuid.New(), d, start)
			if tc.valid && err != nil || !tc.valid && !errors.Is(err, ErrInvalidDetails) {
				t.Fatalf("valid=%t, got %v", tc.valid, err)
			}
		})
	}
}

func TestInvalidConstructionAndContent(t *testing.T) {
	v := draft(t, publishableDetails())
	for _, test := range []struct {
		id      uuid.UUID
		company uuid.UUID
		author  uuid.UUID
		now     time.Time
	}{
		{uuid.Nil, uuid.New(), uuid.New(), start},
		{uuid.New(), uuid.Nil, uuid.New(), start},
		{uuid.New(), uuid.New(), uuid.Nil, start},
		{uuid.New(), uuid.New(), uuid.New(), time.Time{}},
	} {
		if _, err := NewDraft(test.id, test.company, test.author, publishableDetails(), test.now); !errors.Is(err, ErrInvalidVacancy) {
			t.Fatalf("invalid constructor arguments: %v", err)
		}
	}

	if err := v.Publish(start.Add(-time.Hour)); !errors.Is(err, ErrInvalidVacancy) {
		t.Fatalf("invalid change time: %v", err)
	}

	for _, mutate := range []func(*JobDescription){
		func(d *JobDescription) { d.Title = " " },
		func(d *JobDescription) { d.WorkFormat = "OTHER" },
		func(d *JobDescription) { d.Skills[0].Key = " " },
		func(d *JobDescription) { d.Skills[0].DisplayName = "" },
	} {
		d := publishableDetails()
		mutate(&d)
		if err := v.ReviseDescription(d, start); !errors.Is(err, ErrInvalidDetails) {
			t.Fatalf("invalid details: %v", err)
		}
	}
}

func TestPublishedRequirementsCannotBeRemoved(t *testing.T) {
	v := draft(t, publishableDetails())
	if err := v.Publish(start); err != nil {
		t.Fatal(err)
	}

	before := (*v)
	if err := v.RequireSkills(nil, start); !errors.Is(err, ErrNotPublishable) {
		t.Fatalf("published vacancy lost skill requirements: %v", err)
	}

	if !reflect.DeepEqual(before, (*v)) {
		t.Fatal("rejected skill change modified vacancy")
	}

	if err := v.DescribeRole(strings.Repeat("a", 60), start); err != nil {
		t.Fatal(err)
	}

	if v.JobDescription.Title != before.JobDescription.Title {
		t.Fatal("description change replaced vacancy title")
	}
}
