package profile

import (
	"net/url"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

const (
	Active   Lifecycle = "ACTIVE"
	Archived Lifecycle = "ARCHIVED"
)

const (
	NotLooking   SearchStatus = "NOT_LOOKING"
	OpenToWork   SearchStatus = "OPEN_TO_WORK"
	OpenToOffers SearchStatus = "OPEN_TO_OFFERS"
)

const (
	Private    Visibility = "PRIVATE"
	Recruiters Visibility = "RECRUITERS"
)

const (
	Hidden               ContactVisibility = "HIDDEN"
	AuthorizedRecruiters ContactVisibility = "AUTHORIZED_RECRUITERS"
)

type Lifecycle string

type SearchStatus string

type Visibility string

type ContactVisibility string

type Link struct {
	Label string
	URL   string
}

type Presentation struct {
	DisplayName string
	Headline    string
	About       string
	Location    string
	Timezone    string
	Links       []Link
}

type Profile struct {
	ID                uuid.UUID
	IdentityID        uuid.UUID
	Presentation      Presentation
	Lifecycle         Lifecycle
	SearchStatus      SearchStatus
	Visibility        Visibility
	ContactVisibility ContactVisibility
	value.Revision
}

func New(id, identityID uuid.UUID, presentation Presentation, now time.Time) (*Profile, error) {
	if value.IDs(id, identityID) != nil || now.IsZero() {
		return nil, domain.ErrInvalid
	}

	if err := presentation.Validate(); err != nil {
		return nil, err
	}

	presentation.Links = append([]Link(nil), presentation.Links...)
	return &Profile{
		ID:                id,
		IdentityID:        identityID,
		Presentation:      presentation,
		Lifecycle:         Active,
		SearchStatus:      NotLooking,
		Visibility:        Private,
		ContactVisibility: Hidden,
		Revision:          value.NewRevision(now),
	}, nil
}

func (a *Profile) Archive(now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.Lifecycle == Archived {
		return nil
	}

	a.Lifecycle = Archived
	a.Visibility = Private
	a.ContactVisibility = Hidden
	a.SearchStatus = NotLooking
	a.Advance(now)
	return nil
}

func (a *Profile) Rename(name string, now time.Time) error {
	p := a.Presentation
	p.DisplayName = name
	return a.RevisePresentation(p, now)
}

func (a *Profile) Describe(headline, about string, now time.Time) error {
	p := a.Presentation
	p.Headline = headline
	p.About = about
	return a.RevisePresentation(p, now)
}

func (a *Profile) MoveTo(location, timezone string, now time.Time) error {
	p := a.Presentation
	p.Location = location
	p.Timezone = timezone
	return a.RevisePresentation(p, now)
}

func (a *Profile) SetLinks(links []Link, now time.Time) error {
	p := a.Presentation
	p.Links = links
	return a.RevisePresentation(p, now)
}

func (a *Profile) ChangeSearchStatus(status SearchStatus, now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.Lifecycle != Active {
		return domain.ErrState
	}

	if !status.Valid() {
		return domain.ErrInvalid
	}

	a.SearchStatus = status
	a.Advance(now)
	return nil
}

func (a *Profile) ChangeVisibility(visibility Visibility, contacts ContactVisibility, now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.Lifecycle != Active {
		return domain.ErrState
	}

	if !visibility.Valid() || !contacts.Valid() {
		return domain.ErrInvalid
	}

	a.Visibility = visibility
	a.ContactVisibility = contacts
	a.Advance(now)
	return nil
}

func (s SearchStatus) Valid() bool { return s == NotLooking || s == OpenToWork || s == OpenToOffers }

func (v Visibility) Valid() bool { return v == Private || v == Recruiters }

func (v ContactVisibility) Valid() bool { return v == Hidden || v == AuthorizedRecruiters }

func (d Presentation) Validate() error {
	if !value.Text(d.DisplayName, 200) || utf8.RuneCountInString(d.Headline) > 300 || utf8.RuneCountInString(d.About) > 10000 || utf8.RuneCountInString(d.Location) > 300 {
		return domain.ErrInvalid
	}

	if d.Timezone != "" {
		if _, err := time.LoadLocation(d.Timezone); err != nil {
			return domain.ErrInvalid
		}
	}

	for _, l := range d.Links {
		u, err := url.Parse(l.URL)
		if err != nil || !value.Text(l.Label, 100) || len(l.URL) > 2048 || u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
			return domain.ErrInvalid
		}
	}

	return nil
}

func (a *Profile) Reactivate(now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.Lifecycle == Active {
		return nil
	}

	a.Lifecycle = Active
	a.Visibility = Private
	a.ContactVisibility = Hidden
	a.SearchStatus = NotLooking
	a.Advance(now)
	return nil
}

func (a *Profile) RevisePresentation(details Presentation, now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.Lifecycle != Active {
		return domain.ErrState
	}

	if err := details.Validate(); err != nil {
		return err
	}

	details.Links = append([]Link(nil), details.Links...)
	a.Presentation = details
	a.Advance(now)
	return nil
}

type Config struct{ MaxLinks int }

func (c Config) Validate() error {
	if c.MaxLinks < 1 {
		return domain.ErrInvalid
	}

	return nil
}
