package company

import (
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/registration"
)

type Profile struct {
	Name         string
	Description  string
	WebsiteURL   string
	Registration registration.Details
}

func (p Profile) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("%w: company name is required", domain.ErrInvalid)
	}

	if err := p.Registration.Validate(); err != nil {
		return err
	}

	if p.WebsiteURL != "" {
		parsed, err := url.Parse(p.WebsiteURL)
		if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.User != nil {
			return fmt.Errorf("%w: company website must be an HTTP or HTTPS URL without credentials", domain.ErrInvalid)
		}
	}

	return nil
}

type Company struct {
	ID          uuid.UUID
	Profile     Profile
	Lifecycle   Lifecycle
	BlockedAt   time.Time
	BlockedBy   uuid.UUID
	BlockReason string
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func New(id uuid.UUID, profile Profile, now time.Time) (*Company, error) {
	if id == uuid.Nil || now.IsZero() {
		return nil, fmt.Errorf("%w: company requires an ID and creation time", domain.ErrInvalid)
	}

	if err := profile.Validate(); err != nil {
		return nil, err
	}

	return &Company{
		ID:        id,
		Profile:   profile,
		Lifecycle: Active,
		Version:   1,
		CreatedAt: now.UTC(),
		UpdatedAt: now.UTC(),
	}, nil
}

func (c *Company) ReviseProfile(profile Profile, now time.Time) (bool, error) {
	if err := c.RequireActive(); err != nil {
		return false, err
	}

	if err := c.checkChange(now); err != nil {
		return false, err
	}

	if err := profile.Validate(); err != nil {
		return false, err
	}
	registrationChanged := c.Profile.Registration != profile.Registration
	c.Profile = profile
	c.Version++
	c.UpdatedAt = now.UTC()
	return registrationChanged, nil
}

func (c *Company) Block(actorID uuid.UUID, reason string, now time.Time) error {
	if err := c.RequireActive(); err != nil {
		return err
	}

	if err := c.checkChange(now); err != nil {
		return err
	}

	if actorID == uuid.Nil || strings.TrimSpace(reason) == "" {
		return fmt.Errorf("%w: blocking requires an actor and reason", domain.ErrInvalid)
	}
	c.Lifecycle = Blocked
	c.BlockedBy = actorID
	c.BlockedAt = now.UTC()
	c.BlockReason = strings.TrimSpace(reason)
	c.Version++
	c.UpdatedAt = now.UTC()
	return nil
}

func (c *Company) Unblock(now time.Time) error {
	if c.Lifecycle != Blocked {
		return fmt.Errorf("%w: only blocked companies can be unblocked", domain.ErrState)
	}

	if err := c.checkChange(now); err != nil {
		return err
	}
	c.Lifecycle = Active
	c.BlockedBy = uuid.Nil
	c.BlockedAt = time.Time{}
	c.BlockReason = ""
	c.Version++
	c.UpdatedAt = now.UTC()
	return nil
}

func (c *Company) RequireActive() error {
	if c.Lifecycle != Active {
		return fmt.Errorf("%w: company is not active", domain.ErrState)
	}

	return nil
}

func (c *Company) ExpectVersion(expected int64) error {
	if expected < 1 || c.Version != expected {
		return fmt.Errorf("%w: expected %d, actual %d", domain.ErrVersionConflict, expected, c.Version)
	}

	return nil
}

func (c *Company) checkChange(now time.Time) error {
	if now.IsZero() || now.Before(c.UpdatedAt) || c.Version < 1 || c.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid company modification time or version", domain.ErrInvalid)
	}

	return nil
}
