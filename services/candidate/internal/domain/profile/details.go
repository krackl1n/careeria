package profile

import (
	"net/url"
	"time"
	"unicode/utf8"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

const MaxLinks = 10

type Lifecycle string

const (
	Active   Lifecycle = "ACTIVE"
	Archived Lifecycle = "ARCHIVED"
)

type SearchStatus string

const (
	NotLooking   SearchStatus = "NOT_LOOKING"
	OpenToWork   SearchStatus = "OPEN_TO_WORK"
	OpenToOffers SearchStatus = "OPEN_TO_OFFERS"
)

func (s SearchStatus) Valid() bool { return s == NotLooking || s == OpenToWork || s == OpenToOffers }

type Visibility string

const (
	Private    Visibility = "PRIVATE"
	Recruiters Visibility = "RECRUITERS"
)

func (v Visibility) Valid() bool { return v == Private || v == Recruiters }

type ContactVisibility string

const (
	Hidden               ContactVisibility = "HIDDEN"
	AuthorizedRecruiters ContactVisibility = "AUTHORIZED_RECRUITERS"
)

func (v ContactVisibility) Valid() bool { return v == Hidden || v == AuthorizedRecruiters }

type Link struct{ Label, URL string }
type Details struct {
	DisplayName, Headline, About, Location, Timezone string
	Links                                            []Link
}

func (d Details) Validate() error {
	if !value.Text(d.DisplayName, 200) || utf8.RuneCountInString(d.Headline) > 300 || utf8.RuneCountInString(d.About) > 10000 || utf8.RuneCountInString(d.Location) > 300 || len(d.Links) > MaxLinks {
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
