package vacancy

import (
	"context"
	"errors"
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

func TestPostgresRepository(t *testing.T) {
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

	defer client.Close()
	repo := NewPostgresRepository(client)
	now := time.Now().UTC().Truncate(time.Microsecond)
	company := uuid.New()
	details := domain.JobDescription{
		Title:       "Engineer",
		Description: strings.Repeat("a", 50),
		WorkFormat:  domain.WorkRemote,
	}
	entity, err := domain.NewDraft(uuid.New(), company, uuid.New(), details, now)
	if err != nil {
		t.Fatal(err)
	}

	requestID, requestHash := uuid.New(), "hash"
	if err := repo.Create(ctx, entity, requestID, requestHash); err != nil {
		t.Fatal(err)
	}

	if err := repo.Create(ctx, entity, requestID, requestHash); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate: %v", err)
	}

	stored, err := repo.Get(ctx, entity.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, hash, err := creationrepo.NewPostgresRepository(client).Get(ctx, requestID)
	if err != nil || hash != requestHash || stored.ID != entity.ID {
		t.Fatalf("get by request: %v", err)
	}

	details.Skills = []domain.SkillRequirement{{
		Key:         "go",
		DisplayName: "Go",
	}}
	min := domain.Amount(12345)
	details.Compensation = &domain.Compensation{
		Minimum:  &min,
		Currency: "USD",
		Period:   "MONTH",
	}
	if err := entity.ReviseDescription(details, now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}

	if err := repo.Update(ctx, entity, 1); err != nil {
		t.Fatal(err)
	}

	if err := repo.Update(ctx, entity, 1); !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("stale update: %v", err)
	}

	stored, err = repo.Get(ctx, entity.ID)
	if err != nil {
		t.Fatal(err)
	}

	if *stored.JobDescription.Compensation.Minimum != min || len(stored.JobDescription.Skills) != 1 {
		t.Fatal("compensation or skill lost")
	}

	if err := entity.Publish(now.Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}

	if err := repo.Update(ctx, entity, 2); err != nil {
		t.Fatal(err)
	}

	page, err := repo.ListCompany(ctx, company, true, 1, nil)
	if err != nil || len(page.Vacancies) != 1 {
		t.Fatalf("public page: %v", err)
	}

	details.Skills = []domain.SkillRequirement{{
		Key:         "go",
		DisplayName: "Golang",
	}, {
		Key:         "sql",
		DisplayName: "SQL",
	}}
	if err := entity.ReviseDescription(details, now.Add(3*time.Second)); err != nil {
		t.Fatal(err)
	}

	if err := repo.Update(ctx, entity, 3); err != nil {
		t.Fatal(err)
	}

	details.Skills = details.Skills[1:]
	if err := entity.ReviseDescription(details, now.Add(4*time.Second)); err != nil {
		t.Fatal(err)
	}

	if err := repo.Update(ctx, entity, 4); err != nil {
		t.Fatal(err)
	}

	stored, err = repo.Get(ctx, entity.ID)
	if err != nil || len(stored.JobDescription.Skills) != 1 || stored.JobDescription.Skills[0].Key != "sql" {
		t.Fatalf("replace skills: %v", err)
	}

	second, err := domain.NewDraft(uuid.New(), company, uuid.New(), details, now.Add(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.Create(ctx, second, uuid.New(), "second"); err != nil {
		t.Fatal(err)
	}

	if err := second.Publish(now.Add(6 * time.Second)); err != nil {
		t.Fatal(err)
	}

	if err := repo.Update(ctx, second, 1); err != nil {
		t.Fatal(err)
	}

	if err := entity.Archive(now.Add(6 * time.Second)); err != nil {
		t.Fatal(err)
	}

	if err := repo.Update(ctx, entity, 5); err != nil {
		t.Fatal(err)
	}

	if err := entity.Reactivate(now.Add(7 * time.Second)); err != nil {
		t.Fatal(err)
	}

	if err := repo.Update(ctx, entity, 6); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name   string
		public bool
		first  uuid.UUID
		second uuid.UUID
	}{
		{"company order", false, second.ID, entity.ID},
		{"public order", true, entity.ID, second.ID},
	} {
		t.Run(test.name, func(t *testing.T) {
			page, err := repo.ListCompany(ctx, company, test.public, 1, nil)
			if err != nil {
				t.Fatal(err)
			}

			if len(page.Vacancies) != 1 || page.Next == nil || page.Vacancies[0].ID != test.first {
				t.Fatalf("wrong first page: %+v", page)
			}

			next, err := repo.ListCompany(ctx, company, test.public, 1, page.Next)
			if err != nil {
				t.Fatal(err)
			}

			if len(next.Vacancies) != 1 || next.Next != nil || next.Vacancies[0].ID != test.second {
				t.Fatalf("wrong next page: %+v", next)
			}
		})
	}

}
