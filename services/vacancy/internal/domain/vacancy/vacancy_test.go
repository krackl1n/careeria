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

func TestNewDraft(t *testing.T) {
	for _, tc := range []struct {
		name           string
		missingID      bool
		missingCompany bool
		missingAuthor  bool
		missingTime    bool
		invalidTitle   bool
	}{
		{name: "valid"},
		{
			name:      "missing ID",
			missingID: true,
		},
		{
			name:           "missing company",
			missingCompany: true,
		},
		{
			name:          "missing author",
			missingAuthor: true,
		},
		{
			name:        "missing time",
			missingTime: true,
		},
		{
			name:         "empty title",
			invalidTitle: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id, company, author, now := uuid.New(), uuid.New(), uuid.New(), start
			if tc.missingID {
				id = uuid.Nil
			}
			if tc.missingCompany {
				company = uuid.Nil
			}
			if tc.missingAuthor {
				author = uuid.Nil
			}
			if tc.missingTime {
				now = time.Time{}
			}
			details := publishableDetails()
			location := "Moscow"
			zero := Amount(0)
			details.Location = &location
			details.Compensation = &Compensation{
				Minimum:  &zero,
				Currency: "RUB",
				Period:   "MONTH",
			}
			if tc.invalidTitle {
				details.Title = " "
			}
			v, err := NewDraft(id, company, author, details, now)
			invalid := tc.missingID || tc.missingCompany || tc.missingAuthor || tc.missingTime || tc.invalidTitle
			if invalid {
				if err == nil {
					t.Fatal("invalid construction accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			details.Skills[0].Key = "changed"
			location = "Other"
			zero = 100
			if v.Version != 1 || v.Status != StatusDraft || !v.PublishedAt.IsZero() || v.JobDescription.Skills[0].Key != "go" || *v.JobDescription.Location != "Moscow" || *v.JobDescription.Compensation.Minimum != 0 {
				t.Fatal("defaults, normalization or value ownership lost")
			}
		})
	}
}

func TestPublish(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     Status
		incomplete bool
		past       bool
	}{
		{
			name:   "draft",
			status: StatusDraft,
		},
		{
			name:   "published",
			status: StatusPublished,
		},
		{
			name:   "archived",
			status: StatusArchived,
		},
		{
			name:   "closed",
			status: StatusClosed,
		},
		{
			name:       "incomplete",
			status:     StatusDraft,
			incomplete: true,
		},
		{
			name:   "past time",
			status: StatusDraft,
			past:   true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := draft(t, publishableDetails())
			v.Status = tc.status
			if tc.status != StatusDraft {
				v.FirstPublishedAt = start
				v.PublishedAt = start
			}
			if tc.incomplete {
				v.JobDescription.Skills = nil
			}
			before := *v
			now := start.Add(time.Hour)
			if tc.past {
				now = start.Add(-time.Hour)
			}
			err := v.Publish(now)
			var want error
			if tc.past {
				want = ErrInvalidVacancy
			} else if tc.status != StatusDraft {
				want = ErrInvalidTransition
			} else if tc.incomplete {
				want = ErrNotPublishable
			}
			if !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
			if err != nil {
				if !reflect.DeepEqual(before, *v) {
					t.Fatal("rejected transition changed vacancy")
				}
				return
			}
			if v.Status != StatusPublished || v.Version != before.Version+1 || !v.UpdatedAt.Equal(now) || v.ID != before.ID || v.CompanyID != before.CompanyID || v.CreatedAt != before.CreatedAt {
				t.Fatal("transition changed identity or lost revision")
			}
			if !v.FirstPublishedAt.Equal(now) || !v.PublishedAt.Equal(now) {
				t.Fatal("publication timestamps lost")
			}
		})
	}
}

func TestArchive(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     Status
		incomplete bool
		past       bool
	}{
		{
			name:   "draft",
			status: StatusDraft,
		},
		{
			name:   "published",
			status: StatusPublished,
		},
		{
			name:   "archived",
			status: StatusArchived,
		},
		{
			name:   "closed",
			status: StatusClosed,
		},
		{
			name:       "incomplete",
			status:     StatusPublished,
			incomplete: true,
		},
		{
			name:   "past time",
			status: StatusPublished,
			past:   true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := draft(t, publishableDetails())
			v.Status = tc.status
			if tc.status != StatusDraft {
				v.FirstPublishedAt = start
				v.PublishedAt = start
			}
			if tc.incomplete {
				v.JobDescription.Skills = nil
			}
			before := *v
			now := start.Add(time.Hour)
			if tc.past {
				now = start.Add(-time.Hour)
			}
			err := v.Archive(now)
			var want error
			if tc.past {
				want = ErrInvalidVacancy
			} else if tc.status != StatusPublished {
				want = ErrInvalidTransition
			}
			if !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
			if err != nil {
				if !reflect.DeepEqual(before, *v) {
					t.Fatal("rejected transition changed vacancy")
				}
				return
			}
			if v.Status != StatusArchived || v.Version != before.Version+1 || !v.UpdatedAt.Equal(now) || v.ID != before.ID || v.CompanyID != before.CompanyID || v.CreatedAt != before.CreatedAt {
				t.Fatal("transition changed identity or lost revision")
			}
		})
	}
}

func TestReactivate(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     Status
		incomplete bool
		past       bool
	}{
		{
			name:   "draft",
			status: StatusDraft,
		},
		{
			name:   "published",
			status: StatusPublished,
		},
		{
			name:   "archived",
			status: StatusArchived,
		},
		{
			name:   "closed",
			status: StatusClosed,
		},
		{
			name:       "incomplete",
			status:     StatusArchived,
			incomplete: true,
		},
		{
			name:   "past time",
			status: StatusArchived,
			past:   true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := draft(t, publishableDetails())
			v.Status = tc.status
			if tc.status != StatusDraft {
				v.FirstPublishedAt = start
				v.PublishedAt = start
			}
			if tc.incomplete {
				v.JobDescription.Skills = nil
			}
			before := *v
			now := start.Add(time.Hour)
			if tc.past {
				now = start.Add(-time.Hour)
			}
			err := v.Reactivate(now)
			var want error
			if tc.past {
				want = ErrInvalidVacancy
			} else if tc.status != StatusArchived {
				want = ErrInvalidTransition
			} else if tc.incomplete {
				want = ErrNotPublishable
			}
			if !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
			if err != nil {
				if !reflect.DeepEqual(before, *v) {
					t.Fatal("rejected transition changed vacancy")
				}
				return
			}
			if v.Status != StatusPublished || v.Version != before.Version+1 || !v.UpdatedAt.Equal(now) || v.ID != before.ID || v.CompanyID != before.CompanyID || v.CreatedAt != before.CreatedAt {
				t.Fatal("transition changed identity or lost revision")
			}
			if !v.FirstPublishedAt.Equal(before.FirstPublishedAt) || !v.PublishedAt.Equal(now) {
				t.Fatal("publication history lost")
			}
		})
	}
}

func TestClose(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     Status
		incomplete bool
		past       bool
	}{
		{
			name:   "draft",
			status: StatusDraft,
		},
		{
			name:   "published",
			status: StatusPublished,
		},
		{
			name:   "archived",
			status: StatusArchived,
		},
		{
			name:   "closed",
			status: StatusClosed,
		},
		{
			name:       "incomplete",
			status:     StatusPublished,
			incomplete: true,
		},
		{
			name:   "past time",
			status: StatusPublished,
			past:   true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := draft(t, publishableDetails())
			v.Status = tc.status
			if tc.status != StatusDraft {
				v.FirstPublishedAt = start
				v.PublishedAt = start
			}
			if tc.incomplete {
				v.JobDescription.Skills = nil
			}
			before := *v
			now := start.Add(time.Hour)
			if tc.past {
				now = start.Add(-time.Hour)
			}
			err := v.Close(now)
			var want error
			if tc.past {
				want = ErrInvalidVacancy
			} else if tc.status != StatusPublished {
				want = ErrInvalidTransition
			}
			if !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
			if err != nil {
				if !reflect.DeepEqual(before, *v) {
					t.Fatal("rejected transition changed vacancy")
				}
				return
			}
			if v.Status != StatusClosed || v.Version != before.Version+1 || !v.UpdatedAt.Equal(now) || v.ID != before.ID || v.CompanyID != before.CompanyID || v.CreatedAt != before.CreatedAt {
				t.Fatal("transition changed identity or lost revision")
			}
			if !v.ClosedAt.Equal(now) {
				t.Fatal("close timestamp lost")
			}
		})
	}
}

func TestReviseDescription(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status Status
		change func(*JobDescription)
		want   error
	}{
		{
			"draft",
			StatusDraft,
			func(d *JobDescription) { d.Title = "Analyst" },
			nil,
		},
		{
			"published",
			StatusPublished,
			func(d *JobDescription) { d.Title = "Analyst" },
			nil,
		},
		{
			"closed",
			StatusClosed,
			func(d *JobDescription) { d.Title = "Analyst" },
			ErrInvalidTransition,
		},
		{
			"empty title",
			StatusDraft,
			func(d *JobDescription) { d.Title = " " },
			ErrInvalidDetails,
		},
		{
			"invalid work format",
			StatusDraft,
			func(d *JobDescription) { d.WorkFormat = "OTHER" },
			ErrInvalidDetails,
		},
		{
			"duplicate skill",
			StatusDraft,
			func(d *JobDescription) {
				d.Skills = append(d.Skills, SkillRequirement{
					Key:         " GO ",
					DisplayName: "Go",
				})
			},
			ErrInvalidDetails,
		},
		{
			"invalid skill",
			StatusDraft,
			func(d *JobDescription) {
				d.Skills = []SkillRequirement{{
					Key:         "",
					DisplayName: "Go",
				}}
			},
			ErrInvalidDetails,
		},
		{
			"empty skill name",
			StatusDraft,
			func(d *JobDescription) { d.Skills = []SkillRequirement{{Key: "go"}} },
			ErrInvalidDetails,
		},
		{
			"published short description",
			StatusPublished,
			func(d *JobDescription) { d.Description = "short" },
			ErrNotPublishable,
		},
		{
			"published short title",
			StatusPublished,
			func(d *JobDescription) { d.Title = " test " },
			ErrNotPublishable,
		},
		{
			"published no skills",
			StatusPublished,
			func(d *JobDescription) { d.Skills = nil },
			ErrNotPublishable,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := draft(t, publishableDetails())
			v.Status = tc.status
			before := *v
			details := publishableDetails()
			tc.change(&details)
			err := v.ReviseDescription(details, start)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
			if err != nil && !reflect.DeepEqual(before, *v) {
				t.Fatal("invalid description changed vacancy")
			}
			if err == nil && v.JobDescription.Title != strings.TrimSpace(details.Title) {
				t.Fatal("description lost")
			}
		})
	}
}

func TestRequireSkills(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status Status
		skills []SkillRequirement
		want   error
	}{
		{
			"draft clear",
			StatusDraft,
			nil,
			nil,
		},
		{
			"published clear",
			StatusPublished,
			nil,
			ErrNotPublishable,
		},
		{
			"published valid",
			StatusPublished,
			[]SkillRequirement{{
				Key:         "sql",
				DisplayName: "SQL",
			}},
			nil,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := draft(t, publishableDetails())
			v.Status = tc.status
			before := *v
			err := v.RequireSkills(tc.skills, start)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
			if err != nil && !reflect.DeepEqual(before, *v) {
				t.Fatal("rejected skill removal changed vacancy")
			}
			if err == nil && (len(v.JobDescription.Skills) != len(tc.skills) || v.JobDescription.Title != before.JobDescription.Title) {
				t.Fatal("skill change affected role")
			}
		})
	}
}

func TestDescribeRole(t *testing.T) {
	for _, tc := range []struct {
		name        string
		description string
		status      Status
		want        error
	}{
		{
			"draft",
			"short",
			StatusDraft,
			nil,
		},
		{
			"published",
			strings.Repeat("a", 60),
			StatusPublished,
			nil,
		},
		{
			"published incomplete",
			"short",
			StatusPublished,
			ErrNotPublishable,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := draft(t, publishableDetails())
			v.Status = tc.status
			before := *v
			err := v.DescribeRole(tc.description, start)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
			if err != nil && !reflect.DeepEqual(before, *v) {
				t.Fatal("invalid description changed vacancy")
			}
			if err == nil && (v.JobDescription.Title != before.JobDescription.Title || v.JobDescription.Description != tc.description) {
				t.Fatal("description update replaced title")
			}
		})
	}
}

func TestCompensationValidate(t *testing.T) {
	zero, one, limit := Amount(0), Amount(1), maxAmount
	negative, overflow := Amount(-1), maxAmount+1
	for _, tc := range []struct {
		name  string
		c     Compensation
		valid bool
	}{
		{
			"undisclosed",
			Compensation{},
			true,
		},
		{
			"only upper bound",
			Compensation{
				Maximum:  &limit,
				Currency: "EUR",
				Period:   "MONTH",
				TaxBasis: TaxGross,
			},
			true,
		},
		{
			"exact zero",
			Compensation{
				Minimum:  &zero,
				Maximum:  &zero,
				Currency: "RUB",
				Period:   "HOUR",
				TaxBasis: TaxNet,
			},
			true,
		},
		{
			"negative",
			Compensation{
				Minimum:  &negative,
				Currency: "USD",
				Period:   "YEAR",
			},
			false,
		},
		{
			"over precision limit",
			Compensation{
				Maximum:  &overflow,
				Currency: "USD",
				Period:   "YEAR",
			},
			false,
		},
		{
			"inverted range",
			Compensation{
				Minimum:  &one,
				Maximum:  &zero,
				Currency: "EUR",
				Period:   "MONTH",
			},
			false,
		},
		{
			"missing currency",
			Compensation{
				Minimum: &zero,
				Period:  "MONTH",
			},
			false,
		},
		{
			"missing period",
			Compensation{
				Minimum:  &zero,
				Currency: "EUR",
			},
			false,
		},
		{
			"invalid currency",
			Compensation{Currency: "usd"},
			false,
		},
		{
			"invalid tax basis",
			Compensation{TaxBasis: "OTHER"},
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.c.validate()
			if tc.valid && err != nil || !tc.valid && !errors.Is(err, ErrInvalidDetails) {
				t.Fatalf("valid=%t, got %v", tc.valid, err)
			}
		})
	}
}
