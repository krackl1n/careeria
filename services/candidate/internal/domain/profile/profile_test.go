package profile

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func TestArchiveAndReactivation(t *testing.T) {
	now := time.Now().UTC()
	links := []Link{{
		Label: "Portfolio",
		URL:   "https://example.com",
	}}
	a, err := New(uuid.New(), uuid.New(), Presentation{
		DisplayName: "Candidate",
		Links:       links,
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	links[0].URL = "https://mutated.example"
	s := (*a)
	if a.Presentation.Links[0].Label != "Portfolio" || a.Presentation.Links[0].URL != "https://example.com" {
		t.Fatal("state leaked")
	}

	if err := a.ChangeSearchStatus(OpenToWork, now); err != nil {
		t.Fatal(err)
	}

	if err := a.ChangeVisibility(Recruiters, AuthorizedRecruiters, now); err != nil {
		t.Fatal(err)
	}

	if err := a.Archive(now); err != nil {
		t.Fatal(err)
	}

	if err := a.RevisePresentation(Presentation{DisplayName: "Other"}, now); !errors.Is(err, domain.ErrState) {
		t.Fatalf("archived mutation: %v", err)
	}

	if err := a.Reactivate(now); err != nil {
		t.Fatal(err)
	}

	s = (*a)
	if s.Lifecycle != Active || s.Visibility != Private || s.ContactVisibility != Hidden || s.SearchStatus != NotLooking {
		t.Fatal("restore republished profile")
	}

	if err := a.Reactivate(now); err != nil || a.Version != s.Version {
		t.Fatal("restore is not no-op")
	}
}

func TestProfileRejectsUnsafeLinks(t *testing.T) {
	for _, url := range []string{"javascript:alert(1)", "https://user:secret@example.com", "/relative"} {
		_, err := New(uuid.New(), uuid.New(), Presentation{
			DisplayName: "Candidate",
			Links: []Link{{
				Label: "Site",
				URL:   url,
			}},
		}, time.Now())
		if err == nil {
			t.Fatalf("accepted %q", url)
		}
	}
}
