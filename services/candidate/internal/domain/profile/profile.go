package profile

import (
	"fmt"
	"net/url"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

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
	Version           int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func New(id, identityID uuid.UUID, presentation Presentation, now time.Time) (*Profile, error) {
	if value.IDs(id, identityID) != nil || now.IsZero() {
		return nil, fmt.Errorf("%w: profile requires valid identifiers and creation data", domain.ErrInvalid)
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
		Version:           1,
		CreatedAt:         now.UTC(),
		UpdatedAt:         now.UTC(),
	}, nil
}

func (a *Profile) Archive(now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if a.Lifecycle == Archived {
		return nil
	}

	a.Lifecycle = Archived
	a.Visibility = Private
	a.ContactVisibility = Hidden
	a.SearchStatus = NotLooking
	a.advance(now)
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
	if err := a.checkChange(now); err != nil {
		return err
	}

	if a.Lifecycle != Active {
		return domain.ErrState
	}

	if !status.Valid() {
		return fmt.Errorf("%w: unknown job search status", domain.ErrInvalid)
	}

	a.SearchStatus = status
	a.advance(now)
	return nil
}

func (a *Profile) ChangeVisibility(visibility Visibility, contacts ContactVisibility, now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if a.Lifecycle != Active {
		return domain.ErrState
	}

	if !visibility.Valid() || !contacts.Valid() {
		return fmt.Errorf("%w: unknown profile or contact visibility", domain.ErrInvalid)
	}

	a.Visibility = visibility
	a.ContactVisibility = contacts
	a.advance(now)
	return nil
}

func (d Presentation) Validate() error {
	if !value.Text(d.DisplayName, 200) {
		return fmt.Errorf("%w: display name is required and must contain at most 200 characters", domain.ErrInvalid)
	}
	for _, field := range []struct {
		name  string
		value string
		limit int
	}{
		{
			"headline",
			d.Headline,
			300,
		},
		{
			"about",
			d.About,
			10000,
		},
		{
			"location",
			d.Location,
			300,
		},
	} {
		if utf8.RuneCountInString(field.value) > field.limit {
			return fmt.Errorf("%w: %s exceeds %d characters", domain.ErrInvalid, field.name, field.limit)
		}
	}
	if d.Timezone != "" {
		if _, err := time.LoadLocation(d.Timezone); err != nil {
			return fmt.Errorf("%w: unknown timezone %q", domain.ErrInvalid, d.Timezone)
		}
	}
	for _, link := range d.Links {
		u, err := url.Parse(link.URL)
		if err != nil || !value.Text(link.Label, 100) || len(link.URL) > 2048 || u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
			return fmt.Errorf("%w: invalid profile link %q", domain.ErrInvalid, link.Label)
		}
	}
	return nil
}

func (a *Profile) Reactivate(now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if a.Lifecycle == Active {
		return nil
	}

	a.Lifecycle = Active
	a.Visibility = Private
	a.ContactVisibility = Hidden
	a.SearchStatus = NotLooking
	a.advance(now)
	return nil
}

func (a *Profile) RevisePresentation(details Presentation, now time.Time) error {
	if err := a.checkChange(now); err != nil {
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
	a.advance(now)
	return nil
}

func (a *Profile) checkChange(now time.Time) error {
	return value.CheckChange(a.Version, a.UpdatedAt, now)
}

func (a *Profile) advance(now time.Time) {
	a.Version++
	a.UpdatedAt = now.UTC()
}

func (a *Profile) ExpectVersion(expected int64) error {
	if expected < 1 || a.Version != expected {
		return fmt.Errorf("%w: profile version changed", domain.ErrConflict)
	}
	return nil
}

func (a *Profile) RequireOwner(actor uuid.UUID) error {
	if actor == uuid.Nil {
		return fmt.Errorf("%w: profile actor is required", domain.ErrUnauthenticated)
	}
	if a.IdentityID != actor {
		return fmt.Errorf("%w: profile belongs to another identity", domain.ErrNotFound)
	}
	return nil
}

func (a *Profile) RequireActive() error {
	if a.Lifecycle != Active {
		return fmt.Errorf("%w: candidate profile is archived", domain.ErrState)
	}
	return nil
}

func (a *Profile) RegisterSectionChange(actor uuid.UUID, expected int64, now time.Time) error {
	if err := a.RequireOwner(actor); err != nil {
		return err
	}
	if err := a.ExpectVersion(expected); err != nil {
		return err
	}
	if err := a.RequireActive(); err != nil {
		return err
	}
	if err := a.checkChange(now); err != nil {
		return err
	}
	a.advance(now)
	return nil
}

func (a *Profile) ConfirmCreation(actor uuid.UUID, stored, actual string) error {
	if err := a.RequireOwner(actor); err != nil {
		return err
	}
	return domain.MatchFingerprint(stored, actual)
}

type PresentationField string

const (
	DisplayNameField PresentationField = "display_name"
	HeadlineField    PresentationField = "headline"
	AboutField       PresentationField = "about"
	LocationField    PresentationField = "location"
	TimezoneField    PresentationField = "timezone"
	LinksField       PresentationField = "links"
)

func (a *Profile) ReviseFields(fields []PresentationField, values Presentation, now time.Time) error {
	if len(fields) == 0 {
		return fmt.Errorf("%w: presentation changes are empty", domain.ErrInvalid)
	}
	next := a.Presentation
	for _, field := range fields {
		switch field {
		case DisplayNameField:
			next.DisplayName = values.DisplayName
		case HeadlineField:
			next.Headline = values.Headline
		case AboutField:
			next.About = values.About
		case LocationField:
			next.Location = values.Location
		case TimezoneField:
			next.Timezone = values.Timezone
		case LinksField:
			next.Links = values.Links
		default:
			return fmt.Errorf("%w: unsupported presentation field %q", domain.ErrInvalid, field)
		}
	}
	return a.RevisePresentation(next, now)
}

func (p *Profile) ReadableBy(actor uuid.UUID) (bool, error) {
	if actor == uuid.Nil {
		return false, fmt.Errorf("%w: profile reader is missing", domain.ErrUnauthenticated)
	}
	if p.IdentityID == actor {
		return true, nil
	}
	if p.Lifecycle != Active || p.Visibility != Recruiters {
		return false, fmt.Errorf("%w: profile is hidden", domain.ErrNotFound)
	}
	return false, nil
}
