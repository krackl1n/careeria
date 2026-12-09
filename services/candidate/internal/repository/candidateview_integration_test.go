package repository_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/app"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

func TestScanDiscoverableCardinality(t *testing.T) {
	for _, tt := range []struct {
		name     string
		children int
	}{
		{
			"no children",
			0,
		},
		{
			"multiple children",
			3,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := database(t)
			repos, err := app.New(&app.Dependencies{Postgres: client})
			must(t, err)
			ctx := context.Background()
			now := time.Now().UTC().Truncate(time.Microsecond)
			for i := 0; i < 2; i++ {
				links := []profile.Link{}
				skills := []skillset.Skill{}
				for j := 0; j < tt.children; j++ {
					key := fmt.Sprintf("item-%d-%d", i, j)
					links = append(links, profile.Link{
						Label: key,
						URL:   "https://example.com/" + key,
					})
					skills = append(skills, skillset.Skill{
						Key:         key,
						DisplayName: key,
					})
				}
				p, err := profile.New(uuid.New(), uuid.New(), profile.Presentation{
					DisplayName: fmt.Sprintf("Candidate %d", i),
					Links:       links,
				}, now.Add(time.Duration(i)*time.Second))
				must(t, err)
				must(t, repos.Profiles().Create(ctx, p, uuid.New(), "request"))
				must(t, p.ChangeVisibility(profile.Recruiters, profile.Hidden, p.CreatedAt))
				must(t, repos.Profiles().Update(ctx, p, 1))
				set, err := skillset.New(p.ID, p.CreatedAt)
				must(t, err)
				must(t, repos.Skills().Create(ctx, set))
				must(t, set.SetSkills(skills, p.CreatedAt))
				must(t, repos.Skills().Update(ctx, set, 1))
				pref, err := preferences.New(p.ID, p.CreatedAt)
				must(t, err)
				must(t, repos.Preferences().Create(ctx, pref))
			}
			page, err := repos.Reader().ScanDiscoverable(ctx, 1, nil)
			must(t, err)
			if len(page.Candidates) != 1 || page.Next == nil {
				t.Fatalf("wrong first page: %+v", page)
			}
			next, err := repos.Reader().ScanDiscoverable(ctx, 1, page.Next)
			must(t, err)
			if len(next.Candidates) != 1 || next.Next != nil || next.Candidates[0].CandidateID == page.Candidates[0].CandidateID {
				t.Fatalf("duplicate or missing candidate: %+v", next)
			}
			for _, card := range append(page.Candidates, next.Candidates...) {
				if len(card.Skills) != tt.children || len(card.Details.Links) != tt.children {
					t.Fatalf("child collections multiplied or lost: %+v", card)
				}
				for j := 0; j < tt.children; j++ {
					if card.Skills[j].Key != card.Details.Links[j].Label {
						t.Fatal("collections mixed between candidate roots")
					}
				}
			}
		})
	}
}

func candidateViewFixture(t *testing.T, children int) (*app.App, *profile.Profile) {
	t.Helper()
	repos, err := app.New(&app.Dependencies{Postgres: database(t)})
	must(t, err)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	p, err := profile.New(uuid.New(), uuid.New(), profile.Presentation{DisplayName: "Candidate"}, now)
	must(t, err)
	must(t, repos.Profiles().Create(ctx, p, uuid.New(), "profile"))
	preferences, err := preferences.New(p.ID, now)
	must(t, err)
	must(t, repos.Preferences().Create(ctx, preferences))
	skills, err := skillset.New(p.ID, now)
	must(t, err)
	must(t, repos.Skills().Create(ctx, skills))
	resumePreference, err := resumepreference.New(p.ID, now)
	must(t, err)
	must(t, repos.ResumePreferences().Create(ctx, resumePreference))
	for i := 0; i < children; i++ {
		exp, err := experience.New(uuid.New(), p.ID, experience.Employment{
			CompanyName: fmt.Sprintf("Company %d", i),
			Title:       "Engineer",
			StartedOn:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		}, now)
		must(t, err)
		must(t, repos.Experiences().Create(ctx, exp, uuid.New(), "experience"))
		edu, err := education.New(uuid.New(), p.ID, education.Studies{Institution: fmt.Sprintf("University %d", i)}, now)
		must(t, err)
		must(t, repos.Educations().Create(ctx, edu, uuid.New(), "education"))
	}
	return repos, p
}

func TestGetDiscoverable(t *testing.T) {
	for _, tc := range []struct {
		name     string
		children int
		private  bool
		archived bool
		want     error
	}{
		{name: "without children"},
		{
			name:     "multiple children",
			children: 3,
		},
		{
			name:     "private",
			children: 3,
			private:  true,
			want:     domain.ErrNotFound,
		},
		{
			name:     "archived",
			children: 3,
			archived: true,
			want:     domain.ErrNotFound,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repos, p := candidateViewFixture(t, tc.children)
			ctx := context.Background()
			if !tc.private {
				must(t, p.ChangeVisibility(profile.Recruiters, profile.Hidden, p.UpdatedAt))
				must(t, repos.Profiles().Update(ctx, p, 1))
			}
			if tc.archived {
				before := p.Version
				must(t, p.Archive(p.UpdatedAt))
				must(t, repos.Profiles().Update(ctx, p, before))
			}
			doc, err := repos.Reader().GetDiscoverable(ctx, p.ID)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
			if err != nil {
				return
			}
			if doc.Card.CandidateID != p.ID || len(doc.Experiences) != tc.children || len(doc.Educations) != tc.children {
				t.Fatal("1:N child relations multiplied or lost document")
			}
			seen := map[uuid.UUID]bool{}
			for _, e := range doc.Experiences {
				if e.CandidateID != p.ID || seen[e.ID] {
					t.Fatal("duplicate or foreign experience")
				}
				seen[e.ID] = true
			}
		})
	}
}

func TestGetOwn(t *testing.T) {
	for _, tc := range []struct {
		name     string
		children int
	}{
		{
			"no children",
			0,
		},
		{
			"multiple children",
			3,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repos, p := candidateViewFixture(t, tc.children)
			own, err := repos.Reader().GetOwn(context.Background(), p.IdentityID)
			must(t, err)
			if own.Profile.ID != p.ID || own.Skills.Version != 1 || own.Preferences.Version != 1 || own.ResumePreference.Version != 1 || len(own.Experiences) != tc.children || len(own.Educations) != tc.children {
				t.Fatal("1:1 roots or 1:N children lost in own projection")
			}
		})
	}
}
