package vacancy_test

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/postgres"
	event "github.com/krackl1n/careeria/services/vacancy/internal/domain/event"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"github.com/krackl1n/careeria/services/vacancy/internal/integrations/events"
	"github.com/krackl1n/careeria/services/vacancy/internal/integrations/fingerprint"
	creationrepo "github.com/krackl1n/careeria/services/vacancy/internal/repository/creationrequest"
	"github.com/krackl1n/careeria/services/vacancy/internal/repository/outbox"
	repository "github.com/krackl1n/careeria/services/vacancy/internal/repository/vacancy"
	"github.com/krackl1n/careeria/services/vacancy/internal/service/creation"
	inputdto "github.com/krackl1n/careeria/services/vacancy/internal/transport/grpc/vacancy/converter"
	uc "github.com/krackl1n/careeria/services/vacancy/internal/usecase/vacancy"
	query "github.com/krackl1n/careeria/services/vacancy/internal/usecase/vacancyquery"
	"github.com/krackl1n/careeria/txmanager"
)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

type ids struct{}

func (ids) New() uuid.UUID { return uuid.New() }

type failingOutbox struct{}

func (failingOutbox) Create(context.Context, event.Message) error {
	return errors.New("outbox unavailable")
}

func TestCommandsAndQueries(t *testing.T) {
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
	repo := repository.NewPostgresRepository(client)
	transaction := txmanager.New[pgx.Tx](client)
	clock := fixedClock{now: time.Now().UTC().Truncate(time.Microsecond)}
	service, err := uc.NewService(repo, &events.Recorder{
		IDs:    ids{},
		Outbox: outbox.NewPostgresRepository(client),
	}, transaction, clock, ids{}, creation.Reader{
		Index:     creationrepo.NewPostgresRepository(client),
		Vacancies: repo,
	}, fingerprint.Fingerprints{})
	if err != nil {
		t.Fatal(err)
	}

	input := inputdto.VacancyCreateDraftInput{
		RequestID: uuid.New(),
		CompanyID: uuid.New(),
		AuthorID:  uuid.New(),
		Details: domain.JobDescription{
			Title:       "Engineer",
			Description: strings.Repeat("a", 50),
			WorkFormat:  domain.WorkRemote,
			Skills: []domain.SkillRequirement{{
				Key:         "go",
				DisplayName: "Go",
			}},
		},
	}
	created, err := service.CreateDraft(ctx, input.RequestID, input.CompanyID, input.AuthorID, input.Details)
	if err != nil {
		t.Fatal(err)
	}

	repeated, err := service.CreateDraft(ctx, input.RequestID, input.CompanyID, input.AuthorID, input.Details)
	if err != nil || repeated.ID != created.ID || !repeated.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("idempotent create: %+v %v", repeated, err)
	}

	changed := input
	changed.Details.Title = "Another title"
	if _, err := service.CreateDraft(ctx, changed.RequestID, changed.CompanyID, changed.AuthorID, changed.Details); !errors.Is(err, uc.ErrIdempotencyConflict) {
		t.Fatalf("conflicting create: %v", err)
	}

	broken, err := uc.NewService(repo, &events.Recorder{
		IDs:    ids{},
		Outbox: failingOutbox{},
	}, transaction, clock, ids{}, creation.Reader{
		Index:     creationrepo.NewPostgresRepository(client),
		Vacancies: repo,
	}, fingerprint.Fingerprints{})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := broken.Publish(ctx, created.ID, 1); err == nil {
		t.Fatal("expected outbox failure")
	}

	entity, err := repo.Get(ctx, created.ID)
	if err != nil || entity.Version != 1 || entity.Status != domain.StatusDraft {
		t.Fatalf("rollback failed: %v", err)
	}

	published, err := service.Publish(ctx, created.ID, 1)
	if err != nil || published.Version != 2 {
		t.Fatalf("publish: %v", err)
	}

	if _, err := service.Publish(ctx, created.ID, 1); !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("stale version: %v", err)
	}

	if _, err := service.UpdateDetails(ctx, created.ID, 2, []domain.DescriptionField{domain.SkillsField}, domain.JobDescription{}); !errors.Is(err, domain.ErrNotPublishable) {
		t.Fatalf("invalid published edit: %v", err)
	}

	queries, err := query.NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	card, err := queries.Get(ctx, created.ID, query.ViewPublic)
	if err != nil || card == nil || card.ID != created.ID {
		t.Fatalf("public card: %v", err)
	}

	page, err := queries.ListCompany(ctx,
		input.CompanyID,
		query.ViewPublic,
		1, nil,
	)
	if err != nil || len(page.Vacancies) != 1 {
		t.Fatalf("public page: %v", err)
	}

	secondInput := input
	secondInput.RequestID = uuid.New()
	second, err := service.CreateDraft(ctx, secondInput.RequestID, secondInput.CompanyID, secondInput.AuthorID, secondInput.Details)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := service.Publish(ctx, second.ID, 1); err != nil {
		t.Fatal(err)
	}

	page, err = queries.ListCompany(ctx,
		input.CompanyID,
		query.ViewPublic,
		1, nil,
	)
	if err != nil || len(page.Vacancies) != 1 || page.Next == nil {
		t.Fatalf("first page: %v", err)
	}

	next, err := queries.ListCompany(ctx,
		input.CompanyID,
		query.ViewPublic,
		1,
		page.Next,
	)
	if err != nil || len(next.Vacancies) != 1 || next.Next != nil || (*next.Vacancies[0]).ID == (*page.Vacancies[0]).ID {
		t.Fatalf("next page: %v", err)
	}

	if _, err := service.Archive(ctx, created.ID, 2); err != nil {
		t.Fatal(err)
	}

	if _, err := queries.Get(ctx, created.ID, query.ViewPublic); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("archived publicly visible: %v", err)
	}

	if _, err := service.Reactivate(ctx, created.ID, 3); err != nil {
		t.Fatal(err)
	}

	if _, err := service.Close(ctx, created.ID, 4); err != nil {
		t.Fatal(err)
	}

	var count int
	if err := client.Pool().QueryRow(ctx, "select count(*) from outbox_messages where aggregate_id=$1", created.ID).Scan(&count); err != nil || count != 5 {
		t.Fatalf("events count %d: %v", count, err)
	}
}
