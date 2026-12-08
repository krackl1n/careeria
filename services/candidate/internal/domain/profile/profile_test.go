package profile

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func profileFixture(t *testing.T, archived bool) *Profile {
	t.Helper()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p, err := New(uuid.New(), uuid.New(), Presentation{
		DisplayName: "Candidate",
		Links: []Link{{
			Label: "Portfolio",
			URL:   "https://example.com",
		}},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if archived {
		if err := p.Archive(now); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func TestNew(t *testing.T) {
	for _, tc := range []struct {
		name  string
		url   string
		valid bool
	}{
		{
			"safe link",
			"https://example.com",
			true,
		},
		{
			"script",
			"javascript:alert(1)",
			false,
		},
		{
			"credentials",
			"https://user:secret@example.com",
			false,
		},
		{
			"relative",
			"/relative",
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			links := []Link{{
				Label: "Portfolio",
				URL:   tc.url,
			}}
			p, err := New(uuid.New(), uuid.New(), Presentation{
				DisplayName: "Candidate",
				Links:       links,
			}, time.Now())
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if !tc.valid {
				return
			}
			links[0].URL = "https://mutated.example"
			if p.Presentation.Links[0].URL != tc.url || p.Version != 1 || p.Lifecycle != Active || p.Visibility != Private || p.ContactVisibility != Hidden || p.SearchStatus != NotLooking {
				t.Fatal("construction defaults or ownership lost")
			}
		})
	}
}

func TestArchive(t *testing.T) {
	for _, tc := range []struct {
		name     string
		archived bool
		advance  bool
	}{
		{
			"active",
			false,
			true,
		},
		{
			"already archived",
			true,
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := profileFixture(t, tc.archived)
			if !tc.archived {
				if err := p.ChangeSearchStatus(OpenToWork, p.UpdatedAt); err != nil {
					t.Fatal(err)
				}
				if err := p.ChangeVisibility(Recruiters, AuthorizedRecruiters, p.UpdatedAt); err != nil {
					t.Fatal(err)
				}
			}
			before := p.Version
			if err := p.Archive(p.UpdatedAt); err != nil {
				t.Fatal(err)
			}
			if p.Lifecycle != Archived || p.Visibility != Private || p.ContactVisibility != Hidden || p.SearchStatus != NotLooking {
				t.Fatal("archive exposed profile")
			}
			if (p.Version > before) != tc.advance {
				t.Fatal("wrong archive revision")
			}
		})
	}
}

func TestReactivate(t *testing.T) {
	for _, tc := range []struct {
		name     string
		archived bool
		advance  bool
	}{
		{
			"archived",
			true,
			true,
		},
		{
			"already active",
			false,
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := profileFixture(t, tc.archived)
			before := p.Version
			if err := p.Reactivate(p.UpdatedAt); err != nil {
				t.Fatal(err)
			}
			if p.Lifecycle != Active || p.Visibility != Private || p.ContactVisibility != Hidden || p.SearchStatus != NotLooking {
				t.Fatal("reactivation republished profile")
			}
			if (p.Version > before) != tc.advance {
				t.Fatal("wrong reactivation revision")
			}
		})
	}
}

func TestRevisePresentation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		archived bool
		details  Presentation
		want     error
	}{
		{
			"valid",
			false,
			Presentation{DisplayName: "Other"},
			nil,
		},
		{
			"invalid name",
			false,
			Presentation{},
			domain.ErrInvalid,
		},
		{
			"archived",
			true,
			Presentation{DisplayName: "Other"},
			domain.ErrState,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := profileFixture(t, tc.archived)
			before := *p
			err := p.RevisePresentation(tc.details, p.UpdatedAt)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
			if err != nil && !reflect.DeepEqual(before, *p) {
				t.Fatal("failed change mutated profile")
			}
			if err == nil && p.Presentation.DisplayName != tc.details.DisplayName {
				t.Fatal("presentation was not revised")
			}
		})
	}
}

func TestChangeSearchStatus(t *testing.T) {
	for _, tc := range []struct {
		name     string
		archived bool
		status   SearchStatus
		want     error
	}{
		{
			"open",
			false,
			OpenToWork,
			nil,
		},
		{
			"offers",
			false,
			OpenToOffers,
			nil,
		},
		{
			"invalid",
			false,
			"OTHER",
			domain.ErrInvalid,
		},
		{
			"archived",
			true,
			OpenToWork,
			domain.ErrState,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := profileFixture(t, tc.archived)
			before := *p
			err := p.ChangeSearchStatus(tc.status, p.UpdatedAt)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
			if err == nil && p.SearchStatus != tc.status {
				t.Fatal("status lost")
			}
			if err != nil && !reflect.DeepEqual(before, *p) {
				t.Fatal("rejected status mutated profile")
			}
		})
	}
}

func TestChangeVisibility(t *testing.T) {
	for _, tc := range []struct {
		name       string
		archived   bool
		visibility Visibility
		contacts   ContactVisibility
		want       error
	}{
		{
			"public",
			false,
			Recruiters,
			AuthorizedRecruiters,
			nil,
		},
		{
			"private",
			false,
			Private,
			Hidden,
			nil,
		},
		{
			"invalid visibility",
			false,
			"OTHER",
			Hidden,
			domain.ErrInvalid,
		},
		{
			"invalid contact visibility",
			false,
			Private,
			"OTHER",
			domain.ErrInvalid,
		},
		{
			"archived",
			true,
			Recruiters,
			Hidden,
			domain.ErrState,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := profileFixture(t, tc.archived)
			before := *p
			err := p.ChangeVisibility(tc.visibility, tc.contacts, p.UpdatedAt)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
			if err == nil && (p.Visibility != tc.visibility || p.ContactVisibility != tc.contacts) {
				t.Fatal("visibility lost")
			}
			if err != nil && !reflect.DeepEqual(before, *p) {
				t.Fatal("rejected visibility mutated profile")
			}
		})
	}
}
