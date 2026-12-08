package vacancy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	creationrepo "github.com/krackl1n/careeria/services/vacancy/internal/repository/creationrequest"
)

type repositoryFixture struct {
	client  *postgres.Client
	repo    *PostgresRepository
	entity  *domain.Vacancy
	request uuid.UUID
	now     time.Time
}

func storageFixture(t *testing.T) *repositoryFixture {
	t.Helper()
	host := os.Getenv("VACANCY_TEST_POSTGRES_HOST")
	if host == "" {
		t.Skip("VACANCY_TEST_POSTGRES_HOST is not set")
	}

	port, err := strconv.Atoi(os.Getenv("VACANCY_TEST_POSTGRES_PORT"))
	if err != nil {
		t.Fatal(err)
	}

	cfg := postgres.DefaultConfig()
	cfg.Connection = postgres.ConnectionConfig{
		Host:     host,
		Port:     port,
		Database: "vacancy",
		User:     "vacancy",
		Password: "vacancy",
		SSLMode:  "disable",
	}
	ctx := context.Background()
	client, err := postgres.New(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = client.Close() })
	now := time.Now().UTC().Truncate(time.Microsecond)
	entity, err := domain.NewDraft(uuid.New(), uuid.New(), uuid.New(), domain.JobDescription{
		Title:       "Engineer",
		Description: strings.Repeat("a", 50),
		WorkFormat:  domain.WorkRemote,
		Skills: []domain.SkillRequirement{{
			Key:         "go",
			DisplayName: "Go",
		}},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	repo := NewPostgresRepository(client)
	key := uuid.New()
	if err := repo.Create(ctx, entity, key, "hash"); err != nil {
		t.Fatal(err)
	}
	return &repositoryFixture{
		client:  client,
		repo:    repo,
		entity:  entity,
		request: key,
		now:     now,
	}
}

func TestCreate(t *testing.T) {
	for _, tc := range []struct {
		name             string
		duplicateID      bool
		duplicateRequest bool
	}{
		{name: "new"},
		{
			name:        "duplicate ID",
			duplicateID: true,
		},
		{
			name:             "duplicate request",
			duplicateRequest: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := storageFixture(t)
			entity := *f.entity
			key := uuid.New()
			if !tc.duplicateID {
				entity.ID = uuid.New()
			}
			if tc.duplicateRequest {
				key = f.request
			}
			err := f.repo.Create(context.Background(), &entity, key, "hash")
			if tc.duplicateID || tc.duplicateRequest {
				if !errors.Is(err, domain.ErrConflict) {
					t.Fatal(err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := f.repo.Get(context.Background(), entity.ID)
			if err != nil || got.ID != entity.ID {
				t.Fatalf("created row missing: %v", err)
			}
		})
	}
}

func TestGet(t *testing.T) {
	for _, tc := range []struct {
		name    string
		missing bool
	}{
		{
			"existing",
			false,
		},
		{
			"missing",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := storageFixture(t)
			id := f.entity.ID
			if tc.missing {
				id = uuid.New()
			}
			got, err := f.repo.Get(context.Background(), id)
			if tc.missing {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatal(err)
				}
				return
			}
			if err != nil || got.ID != id || got.Version != 1 || len(got.JobDescription.Skills) != 1 {
				t.Fatalf("read lost vacancy: %v", err)
			}
		})
	}
}

func TestGetPublished(t *testing.T) {
	for _, tc := range []struct {
		name      string
		published bool
	}{
		{
			"published",
			true,
		},
		{
			"draft hidden",
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := storageFixture(t)
			ctx := context.Background()
			if tc.published {
				if err := f.entity.Publish(f.now); err != nil {
					t.Fatal(err)
				}
				if err := f.repo.Update(ctx, f.entity, 1); err != nil {
					t.Fatal(err)
				}
			}
			got, err := f.repo.GetPublished(ctx, f.entity.ID)
			if !tc.published {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatal(err)
				}
				return
			}
			if err != nil || got.ID != f.entity.ID {
				t.Fatalf("published row missing: %v", err)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	for _, tc := range []struct {
		name         string
		skills       int
		compensation bool
		stale        bool
	}{
		{
			"clear values",
			0,
			false,
			false,
		},
		{
			"replace skills and compensation",
			2,
			true,
			false,
		},
		{
			"stale CAS",
			1,
			false,
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := storageFixture(t)
			ctx := context.Background()
			details := f.entity.JobDescription
			details.Skills = nil
			for i := 0; i < tc.skills; i++ {
				details.Skills = append(details.Skills, domain.SkillRequirement{
					Key:         fmt.Sprintf("skill-%d", i),
					DisplayName: "Skill",
				})
			}
			if tc.compensation {
				minimum := domain.Amount(12345)
				details.Compensation = &domain.Compensation{
					Minimum:  &minimum,
					Currency: "USD",
					Period:   "MONTH",
				}
			}
			if err := f.entity.ReviseDescription(details, f.now); err != nil {
				t.Fatal(err)
			}
			if tc.stale {
				if err := f.repo.Update(ctx, f.entity, 1); err != nil {
					t.Fatal(err)
				}
			}
			err := f.repo.Update(ctx, f.entity, 1)
			if tc.stale {
				if !errors.Is(err, domain.ErrVersionConflict) {
					t.Fatal(err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			got, err := f.repo.Get(ctx, f.entity.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Version != 2 || len(got.JobDescription.Skills) != tc.skills || (got.JobDescription.Compensation != nil) != tc.compensation {
				t.Fatal("replace semantics or CAS lost")
			}
			if tc.compensation && *got.JobDescription.Compensation.Minimum != 12345 {
				t.Fatal("decimal precision lost")
			}
		})
	}
}

func TestCreationRequestGet(t *testing.T) {
	for _, tc := range []struct {
		name    string
		missing bool
	}{
		{
			"existing",
			false,
		},
		{
			"missing",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := storageFixture(t)
			key := f.request
			if tc.missing {
				key = uuid.New()
			}
			id, hash, err := creationrepo.NewPostgresRepository(f.client).Get(context.Background(), key)
			if tc.missing {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatal(err)
				}
				return
			}
			if err != nil || id != f.entity.ID || hash != "hash" {
				t.Fatalf("receipt lost: %v", err)
			}
		})
	}
}

func TestListCompany(t *testing.T) {
	for _, tc := range []struct {
		name   string
		public bool
	}{
		{
			"company creation order",
			false,
		},
		{
			"public publication order",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := storageFixture(t)
			ctx := context.Background()
			if err := f.entity.Publish(f.now.Add(time.Second)); err != nil {
				t.Fatal(err)
			}
			if err := f.repo.Update(ctx, f.entity, 1); err != nil {
				t.Fatal(err)
			}
			second, err := domain.NewDraft(uuid.New(), f.entity.CompanyID, uuid.New(), f.entity.JobDescription, f.now.Add(5*time.Second))
			if err != nil {
				t.Fatal(err)
			}
			if err := f.repo.Create(ctx, second, uuid.New(), "second"); err != nil {
				t.Fatal(err)
			}
			if err := second.Publish(f.now.Add(6 * time.Second)); err != nil {
				t.Fatal(err)
			}
			if err := f.repo.Update(ctx, second, 1); err != nil {
				t.Fatal(err)
			}
			if err := f.entity.Archive(f.now.Add(6 * time.Second)); err != nil {
				t.Fatal(err)
			}
			if err := f.repo.Update(ctx, f.entity, 2); err != nil {
				t.Fatal(err)
			}
			if err := f.entity.Reactivate(f.now.Add(7 * time.Second)); err != nil {
				t.Fatal(err)
			}
			if err := f.repo.Update(ctx, f.entity, 3); err != nil {
				t.Fatal(err)
			}
			wantFirst, wantSecond := second.ID, f.entity.ID
			if tc.public {
				wantFirst, wantSecond = wantSecond, wantFirst
			}
			page, err := f.repo.ListCompany(ctx, f.entity.CompanyID, tc.public, 1, nil)
			if err != nil || len(page.Vacancies) != 1 || page.Next == nil || page.Vacancies[0].ID != wantFirst {
				t.Fatalf("wrong first page: %+v, %v", page, err)
			}
			next, err := f.repo.ListCompany(ctx, f.entity.CompanyID, tc.public, 1, page.Next)
			if err != nil || len(next.Vacancies) != 1 || next.Next != nil || next.Vacancies[0].ID != wantSecond {
				t.Fatalf("wrong tail: %+v, %v", next, err)
			}
		})
	}
}
