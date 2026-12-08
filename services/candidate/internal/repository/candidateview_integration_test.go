package repository_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/app"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

func TestScanDiscoverableCardinality(t *testing.T) {
	for _, tt := range []struct {
		name     string
		children int
	}{{"no children", 0}, {"multiple children", 3}} {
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
