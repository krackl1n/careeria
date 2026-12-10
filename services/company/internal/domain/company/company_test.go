package company

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/registration"
)

func company(t *testing.T) *Company {
	t.Helper()
	entity, err := New(
		uuid.New(),
		Profile{
			Name:         "Employer",
			Description:  "Profile",
			Registration: registration.Details{LegalName: "Employer LLC", Country: "RU", Number: "123"},
		},
		time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}

	return entity
}

func TestNew(t *testing.T) {
	for _, tc := range []struct {
		name    string
		profile Profile
		want    error
	}{
		{name: "minimal company", profile: Profile{Name: "Employer"}},
		{name: "empty name", profile: Profile{Name: " "}, want: domain.ErrInvalid},
		{name: "HTTP website", profile: Profile{Name: "Employer", WebsiteURL: "https://example.com"}},
		{
			name:    "credentials in website",
			profile: Profile{Name: "Employer", WebsiteURL: "https://user:secret@example.com"},
			want:    domain.ErrInvalid,
		},
		{
			name:    "invalid protocol",
			profile: Profile{Name: "Employer", WebsiteURL: "file:///etc/passwd"},
			want:    domain.ErrInvalid,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now().UTC()
			entity, err := New(uuid.New(), tc.profile, now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v,want=%v", err, tc.want)
			}
			if err == nil && (entity.Lifecycle != Active || entity.Version != 1 || entity.CreatedAt != now) {
				t.Fatal("wrong initial company state")
			}
		})
	}
}

func TestReviseProfile(t *testing.T) {
	for _, tc := range []struct {
		name                string
		registrationChanged bool
		blocked             bool
		invalid             bool
		want                error
	}{
		{name: "description change"},
		{name: "registration change", registrationChanged: true},
		{name: "blocked company", blocked: true, want: domain.ErrState},
		{name: "invalid profile", invalid: true, want: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entity := company(t)
			if tc.blocked {
				if err := entity.Block(uuid.New(), "operator block", entity.UpdatedAt); err != nil {
					t.Fatal(err)
				}
			}
			before := *entity
			profile := entity.Profile
			profile.Description = "New profile"
			if tc.registrationChanged {
				profile.Registration.Number = "456"
			}
			if tc.invalid {
				profile.Name = ""
			}
			changed, err := entity.ReviseProfile(profile, entity.UpdatedAt.Add(time.Minute))
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err != nil {
				if *entity != before {
					t.Fatal("failed revision mutated company")
				}
				return
			}
			if changed != tc.registrationChanged || entity.Profile != profile || entity.Version != before.Version+1 {
				t.Fatal("revision lost data or registration-change signal")
			}
		})
	}
}

func TestBlock(t *testing.T) {
	for _, tc := range []struct {
		name   string
		reason string
		actor  uuid.UUID
		want   error
	}{
		{name: "operator block", reason: "legal review", actor: uuid.New()},
		{name: "missing actor", reason: "review", want: domain.ErrInvalid},
		{name: "missing reason", reason: " ", actor: uuid.New(), want: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entity := company(t)
			before := *entity
			err := entity.Block(tc.actor, tc.reason, entity.UpdatedAt.Add(time.Minute))
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err != nil {
				if *entity != before {
					t.Fatal("failed block mutated company")
				}
				return
			}
			if entity.Lifecycle != Blocked || entity.BlockedBy != tc.actor || entity.BlockReason != tc.reason || entity.BlockedAt.IsZero() {
				t.Fatal("block metadata lost")
			}
		})
	}
}

func TestUnblock(t *testing.T) {
	for _, tc := range []struct {
		name    string
		blocked bool
		want    error
	}{{"blocked", true, nil}, {"active", false, domain.ErrState}} {
		t.Run(tc.name, func(t *testing.T) {
			entity := company(t)
			if tc.blocked {
				if err := entity.Block(uuid.New(), "review", entity.UpdatedAt); err != nil {
					t.Fatal(err)
				}
			}
			err := entity.Unblock(entity.UpdatedAt.Add(time.Minute))
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if err == nil && (entity.Lifecycle != Active || entity.BlockedBy != uuid.Nil || !entity.BlockedAt.IsZero() || entity.BlockReason != "") {
				t.Fatal("unblock retained current block metadata")
			}
		})
	}
}
