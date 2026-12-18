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
	"github.com/krackl1n/careeria/services/vacancy/internal/domain/readmodel"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"github.com/krackl1n/careeria/services/vacancy/internal/integrations/events"
	"github.com/krackl1n/careeria/services/vacancy/internal/integrations/fingerprint"
	creationrepo "github.com/krackl1n/careeria/services/vacancy/internal/repository/creationrequest"
	"github.com/krackl1n/careeria/services/vacancy/internal/repository/outbox"
	repository "github.com/krackl1n/careeria/services/vacancy/internal/repository/vacancy"
	"github.com/krackl1n/careeria/services/vacancy/internal/service/creation"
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

func serviceDatabase(t *testing.T) *postgres.Client {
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
	return client
}

func serviceFixture(t *testing.T, client *postgres.Client, broken bool) *uc.Service {
	t.Helper()
	repo := repository.NewPostgresRepository(client)
	var writer interface {
		Create(context.Context, event.Message) error
	} = outbox.NewPostgresRepository(client)
	if broken {
		writer = failingOutbox{}
	}
	service, err := uc.NewService(repo, &events.Recorder{
		IDs:    ids{},
		Outbox: writer,
	}, txmanager.New[pgx.Tx](client), fixedClock{now: time.Now().UTC().Truncate(time.Microsecond)}, ids{}, creation.Reader{
		Index:     creationrepo.NewPostgresRepository(client),
		Vacancies: repo,
	}, fingerprint.Fingerprints{}, activeCompany{})
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func serviceDraft(t *testing.T, service *uc.Service) (*domain.Vacancy, domain.JobDescription) {
	t.Helper()
	details := domain.JobDescription{
		Title:       "Engineer",
		Description: strings.Repeat("a", 50),
		WorkFormat:  domain.WorkRemote,
		Skills: []domain.SkillRequirement{{
			Key:         "go",
			DisplayName: "Go",
		}},
	}
	v, err := service.CreateDraft(context.Background(), uuid.New(), uuid.New(), uuid.New(), details)
	if err != nil {
		t.Fatal(err)
	}
	return v, details
}

func TestCreateDraft(t *testing.T) {
	for _, tc := range []struct {
		name     string
		retry    bool
		mismatch bool
	}{
		{name: "new"},
		{
			name:  "retry",
			retry: true,
		},
		{
			name:     "key mismatch",
			retry:    true,
			mismatch: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := serviceDatabase(t)
			service := serviceFixture(t, client, false)
			ctx := context.Background()
			key, company, author := uuid.New(), uuid.New(), uuid.New()
			details := domain.JobDescription{
				Title:      "Engineer",
				WorkFormat: domain.WorkRemote,
			}
			first, err := service.CreateDraft(ctx, key, company, author, details)
			if err != nil {
				t.Fatal(err)
			}
			result := first
			if tc.retry {
				if tc.mismatch {
					details.Title = "Another"
				}
				result, err = service.CreateDraft(ctx, key, company, author, details)
			}
			if tc.mismatch {
				if !errors.Is(err, domain.ErrIdempotencyConflict) {
					t.Fatal(err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if result.ID != first.ID || result.CreatedAt != first.CreatedAt {
				t.Fatal("idempotent creation duplicated vacancy")
			}
		})
	}
}

func TestPublish(t *testing.T) {
	for _, tc := range []struct {
		name          string
		stale         bool
		outboxFailure bool
	}{
		{name: "success"},
		{
			name:  "stale",
			stale: true,
		},
		{
			name:          "outbox failure",
			outboxFailure: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := serviceDatabase(t)
			service := serviceFixture(t, client, false)
			entity, _ := serviceDraft(t, service)
			ctx := context.Background()
			var err error
			before := *entity
			expected := entity.Version
			if tc.stale {
				expected++
			}
			if tc.outboxFailure {
				service = serviceFixture(t, client, true)
			}
			result, err := service.Publish(ctx, entity.ID, expected)
			if tc.stale {
				if !errors.Is(err, domain.ErrVersionConflict) {
					t.Fatal(err)
				}
			} else if tc.outboxFailure {
				if err == nil {
					t.Fatal("outbox failure ignored")
				}
			} else if err != nil {
				t.Fatal(err)
			}
			stored, readErr := repository.NewPostgresRepository(client).Get(ctx, entity.ID)
			if readErr != nil {
				t.Fatal(readErr)
			}
			var count int
			if readErr := client.Executor(ctx).QueryRow(ctx, "SELECT count(*) FROM public.outbox_messages WHERE aggregate_id=$1", entity.ID).Scan(&count); readErr != nil {
				t.Fatal(readErr)
			}
			if tc.stale || tc.outboxFailure {
				if stored.Version != before.Version || stored.Status != before.Status || int64(count) != before.Version {
					t.Fatal("failed command committed aggregate or event")
				}
				return
			}
			if stored.Version != before.Version+1 || result.ID != entity.ID || int64(count) != stored.Version {
				t.Fatal("aggregate and event not committed together")
			}
		})
	}
}

func TestArchive(t *testing.T) {
	for _, tc := range []struct {
		name          string
		stale         bool
		outboxFailure bool
	}{
		{name: "success"},
		{
			name:  "stale",
			stale: true,
		},
		{
			name:          "outbox failure",
			outboxFailure: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := serviceDatabase(t)
			service := serviceFixture(t, client, false)
			entity, _ := serviceDraft(t, service)
			ctx := context.Background()
			var err error
			entity, err = service.Publish(ctx, entity.ID, entity.Version)
			if err != nil {
				t.Fatal(err)
			}
			before := *entity
			expected := entity.Version
			if tc.stale {
				expected++
			}
			if tc.outboxFailure {
				service = serviceFixture(t, client, true)
			}
			result, err := service.Archive(ctx, entity.ID, expected)
			if tc.stale {
				if !errors.Is(err, domain.ErrVersionConflict) {
					t.Fatal(err)
				}
			} else if tc.outboxFailure {
				if err == nil {
					t.Fatal("outbox failure ignored")
				}
			} else if err != nil {
				t.Fatal(err)
			}
			stored, readErr := repository.NewPostgresRepository(client).Get(ctx, entity.ID)
			if readErr != nil {
				t.Fatal(readErr)
			}
			var count int
			if readErr := client.Executor(ctx).QueryRow(ctx, "SELECT count(*) FROM public.outbox_messages WHERE aggregate_id=$1", entity.ID).Scan(&count); readErr != nil {
				t.Fatal(readErr)
			}
			if tc.stale || tc.outboxFailure {
				if stored.Version != before.Version || stored.Status != before.Status || int64(count) != before.Version {
					t.Fatal("failed command committed aggregate or event")
				}
				return
			}
			if stored.Version != before.Version+1 || result.ID != entity.ID || int64(count) != stored.Version {
				t.Fatal("aggregate and event not committed together")
			}
		})
	}
}

func TestReactivate(t *testing.T) {
	for _, tc := range []struct {
		name          string
		stale         bool
		outboxFailure bool
	}{
		{name: "success"},
		{
			name:  "stale",
			stale: true,
		},
		{
			name:          "outbox failure",
			outboxFailure: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := serviceDatabase(t)
			service := serviceFixture(t, client, false)
			entity, _ := serviceDraft(t, service)
			ctx := context.Background()
			var err error
			entity, err = service.Publish(ctx, entity.ID, entity.Version)
			if err != nil {
				t.Fatal(err)
			}
			entity, err = service.Archive(ctx, entity.ID, entity.Version)
			if err != nil {
				t.Fatal(err)
			}
			before := *entity
			expected := entity.Version
			if tc.stale {
				expected++
			}
			if tc.outboxFailure {
				service = serviceFixture(t, client, true)
			}
			result, err := service.Reactivate(ctx, entity.ID, expected)
			if tc.stale {
				if !errors.Is(err, domain.ErrVersionConflict) {
					t.Fatal(err)
				}
			} else if tc.outboxFailure {
				if err == nil {
					t.Fatal("outbox failure ignored")
				}
			} else if err != nil {
				t.Fatal(err)
			}
			stored, readErr := repository.NewPostgresRepository(client).Get(ctx, entity.ID)
			if readErr != nil {
				t.Fatal(readErr)
			}
			var count int
			if readErr := client.Executor(ctx).QueryRow(ctx, "SELECT count(*) FROM public.outbox_messages WHERE aggregate_id=$1", entity.ID).Scan(&count); readErr != nil {
				t.Fatal(readErr)
			}
			if tc.stale || tc.outboxFailure {
				if stored.Version != before.Version || stored.Status != before.Status || int64(count) != before.Version {
					t.Fatal("failed command committed aggregate or event")
				}
				return
			}
			if stored.Version != before.Version+1 || result.ID != entity.ID || int64(count) != stored.Version {
				t.Fatal("aggregate and event not committed together")
			}
		})
	}
}

func TestClose(t *testing.T) {
	for _, tc := range []struct {
		name          string
		stale         bool
		outboxFailure bool
	}{
		{name: "success"},
		{
			name:  "stale",
			stale: true,
		},
		{
			name:          "outbox failure",
			outboxFailure: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := serviceDatabase(t)
			service := serviceFixture(t, client, false)
			entity, _ := serviceDraft(t, service)
			ctx := context.Background()
			var err error
			entity, err = service.Publish(ctx, entity.ID, entity.Version)
			if err != nil {
				t.Fatal(err)
			}
			before := *entity
			expected := entity.Version
			if tc.stale {
				expected++
			}
			if tc.outboxFailure {
				service = serviceFixture(t, client, true)
			}
			result, err := service.Close(ctx, entity.ID, expected)
			if tc.stale {
				if !errors.Is(err, domain.ErrVersionConflict) {
					t.Fatal(err)
				}
			} else if tc.outboxFailure {
				if err == nil {
					t.Fatal("outbox failure ignored")
				}
			} else if err != nil {
				t.Fatal(err)
			}
			stored, readErr := repository.NewPostgresRepository(client).Get(ctx, entity.ID)
			if readErr != nil {
				t.Fatal(readErr)
			}
			var count int
			if readErr := client.Executor(ctx).QueryRow(ctx, "SELECT count(*) FROM public.outbox_messages WHERE aggregate_id=$1", entity.ID).Scan(&count); readErr != nil {
				t.Fatal(readErr)
			}
			if tc.stale || tc.outboxFailure {
				if stored.Version != before.Version || stored.Status != before.Status || int64(count) != before.Version {
					t.Fatal("failed command committed aggregate or event")
				}
				return
			}
			if stored.Version != before.Version+1 || result.ID != entity.ID || int64(count) != stored.Version {
				t.Fatal("aggregate and event not committed together")
			}
		})
	}
}

func TestUpdateDetails(t *testing.T) {
	for _, tc := range []struct {
		name         string
		removeSkills bool
	}{
		{
			"valid description",
			false,
		},
		{
			"cannot remove published requirements",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := serviceDatabase(t)
			service := serviceFixture(t, client, false)
			entity, _ := serviceDraft(t, service)
			ctx := context.Background()
			entity, err := service.Publish(ctx, entity.ID, entity.Version)
			if err != nil {
				t.Fatal(err)
			}
			fields := []domain.DescriptionField{domain.DescriptionTextField}
			values := domain.JobDescription{Description: strings.Repeat("b", 60)}
			if tc.removeSkills {
				fields = []domain.DescriptionField{domain.SkillsField}
			}
			updated, err := service.UpdateDetails(ctx, entity.ID, entity.Version, fields, values)
			if tc.removeSkills {
				if !errors.Is(err, domain.ErrNotPublishable) {
					t.Fatal(err)
				}
				return
			}
			if err != nil || updated.JobDescription.Description != values.Description || updated.JobDescription.Title != entity.JobDescription.Title {
				t.Fatalf("partial edit lost independent field: %v", err)
			}
		})
	}
}

func TestQueryGet(t *testing.T) {
	for _, tc := range []struct {
		name      string
		published bool
		archived  bool
		public    bool
		visible   bool
	}{
		{
			"private draft",
			false,
			false,
			true,
			false,
		},
		{
			"published",
			true,
			false,
			true,
			true,
		},
		{
			"archived",
			true,
			true,
			true,
			false,
		},
		{
			"company draft",
			false,
			false,
			false,
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := serviceDatabase(t)
			service := serviceFixture(t, client, false)
			v, _ := serviceDraft(t, service)
			ctx := context.Background()
			if tc.published {
				var err error
				v, err = service.Publish(ctx, v.ID, v.Version)
				if err != nil {
					t.Fatal(err)
				}
			}
			if tc.archived {
				var err error
				v, err = service.Archive(ctx, v.ID, v.Version)
				if err != nil {
					t.Fatal(err)
				}
			}
			queries, err := query.NewService(repository.NewPostgresRepository(client))
			if err != nil {
				t.Fatal(err)
			}
			scope := query.ViewCompany
			if tc.public {
				scope = query.ViewPublic
			}
			got, err := queries.Get(ctx, v.ID, scope)
			if !tc.visible {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatal(err)
				}
				return
			}
			if err != nil || got.ID != v.ID {
				t.Fatalf("query lost vacancy: %v", err)
			}
		})
	}
}

func TestQueryListCompany(t *testing.T) {
	for _, tc := range []struct {
		name  string
		scope query.View
		want  int
	}{
		{
			"public",
			query.ViewPublic,
			2,
		},
		{
			"company",
			query.ViewCompany,
			3,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := serviceDatabase(t)
			service := serviceFixture(t, client, false)
			ctx := context.Background()
			company, author := uuid.New(), uuid.New()
			for i := 0; i < 3; i++ {
				v, err := service.CreateDraft(ctx, uuid.New(), company, author, domain.JobDescription{
					Title:       "Engineer",
					Description: strings.Repeat("a", 50),
					WorkFormat:  domain.WorkRemote,
					Skills: []domain.SkillRequirement{{
						Key:         "go",
						DisplayName: "Go",
					}},
				})
				if err != nil {
					t.Fatal(err)
				}
				if i < 2 {
					if _, err := service.Publish(ctx, v.ID, 1); err != nil {
						t.Fatal(err)
					}
				}
			}
			queries, err := query.NewService(repository.NewPostgresRepository(client))
			if err != nil {
				t.Fatal(err)
			}
			var cursor *readmodel.Cursor
			seen := map[uuid.UUID]bool{}
			for {
				page, err := queries.ListCompany(ctx, company, tc.scope, 1, cursor)
				if err != nil {
					t.Fatal(err)
				}
				for _, v := range page.Vacancies {
					if seen[v.ID] {
						t.Fatal("duplicate row across pages")
					}
					seen[v.ID] = true
				}
				if page.Next == nil {
					break
				}
				cursor = page.Next
			}
			if len(seen) != tc.want {
				t.Fatal("query visibility or cursor lost rows")
			}
		})
	}
}

type activeCompany struct{}

func (activeCompany) ActiveCompanyName(context.Context, uuid.UUID, uuid.UUID) (string, error) {
	return "Test company", nil
}
