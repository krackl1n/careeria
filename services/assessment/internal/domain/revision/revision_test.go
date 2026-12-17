package revision_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
	f "github.com/krackl1n/careeria/services/assessment/internal/testutil"
)

func TestConfigurationValidateDraft(t *testing.T) {
	for _, tt := range []struct {
		name   string
		config revision.Configuration
		want   error
	}{
		{name: "incomplete draft"},
		{name: "zero threshold is set", config: revision.Configuration{HasPassingThreshold: true}},
		{name: "minimum limit", config: revision.Configuration{TimeLimit: 10 * time.Minute}},
		{name: "maximum limit", config: revision.Configuration{TimeLimit: 72 * time.Hour}},
		{name: "short limit", config: revision.Configuration{TimeLimit: 9 * time.Minute}, want: domain.ErrInvalid},
		{name: "long limit", config: revision.Configuration{TimeLimit: 72*time.Hour + time.Minute}, want: domain.ErrInvalid},
		{name: "fractional minutes", config: revision.Configuration{TimeLimit: 10*time.Minute + time.Second}, want: domain.ErrInvalid},
		{name: "invalid threshold", config: revision.Configuration{PassingThreshold: 10001, HasPassingThreshold: true}, want: domain.ErrInvalid},
		{name: "threshold presence missing", config: revision.Configuration{PassingThreshold: 7000}, want: domain.ErrInvalid},
		{name: "unknown type", config: revision.Configuration{AssessmentType: "QUIZ"}, want: domain.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.config.ValidateDraft(); !errors.Is(err, tt.want) {
				t.Fatal(err)
			}
		})
	}
}

func TestReplaceDraft(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*revision.Revision, []task.Task) []task.Task
		want   error
	}{
		{name: "replace"},
		{name: "duplicate ID", change: func(r *revision.Revision, tasks []task.Task) []task.Task { return []task.Task{tasks[0], tasks[0]} }, want: domain.ErrInvalid},
		{name: "foreign task", change: func(r *revision.Revision, tasks []task.Task) []task.Task {
			item, _ := task.New(uuid.New(), uuid.New(), "Foreign", "Instructions", uuid.Nil, 100, 0, []string{"go"})
			return []task.Task{item}
		}, want: domain.ErrScope},
		{name: "published", change: func(r *revision.Revision, tasks []task.Task) []task.Task { r.Status = revision.Published; return tasks }, want: domain.ErrImmutable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entity, err := revision.New(uuid.New(), uuid.New(), 1, revision.Configuration{}, f.Now)
			if err != nil {
				t.Fatal(err)
			}
			item, _ := task.New(uuid.New(), entity.ID, "Task", "Instructions", uuid.Nil, 100, 0, []string{"go"})
			tasks := []task.Task{item}
			if tt.change != nil {
				tasks = tt.change(entity, tasks)
			}
			before := *entity
			err = entity.ReplaceDraft(revision.Configuration{}, tasks, f.Now.Add(time.Second))
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
			if err != nil {
				if !reflect.DeepEqual(before, *entity) {
					t.Fatal("rejected draft edit changed revision")
				}
				return
			}
			tasks[0] = task.Task{}
			if entity.Tasks[0].ID() != item.ID() || entity.Version != 2 {
				t.Fatal("draft tasks were aliased or guard was not changed")
			}
		})
	}
}

func TestPublish(t *testing.T) {
	for _, tt := range []struct {
		name      string
		change    func(*revision.Revision)
		languages []string
		want      error
	}{
		{name: "ready", languages: []string{"go"}},
		{name: "unsupported language", languages: []string{"python"}, want: domain.ErrUnsupportedLanguage},
		{name: "no tasks", change: func(r *revision.Revision) { r.Tasks = nil }, languages: []string{"go"}, want: domain.ErrNotReady},
		{name: "missing threshold", change: func(r *revision.Revision) {
			r.Configuration.PassingThreshold = 0
			r.Configuration.HasPassingThreshold = false
		}, languages: []string{"go"}, want: domain.ErrNotReady},
		{name: "missing test suite", change: func(r *revision.Revision) {
			item, _ := task.New(uuid.New(), r.ID, "Task", "Instructions", uuid.Nil, 100, 0, []string{"go"})
			r.Tasks = []task.Task{item}
		}, languages: []string{"go"}, want: domain.ErrNotReady},
		{name: "unsupported algorithm", change: func(r *revision.Revision) {
			policy, _ := grading.NewStrictAuto("v2")
			r.Configuration.ScoringPolicy = policy
		}, languages: []string{"go"}, want: domain.ErrUnsupportedAlgorithm},
		{name: "already published", change: func(r *revision.Revision) { r.Status = revision.Published }, languages: []string{"go"}, want: domain.ErrImmutable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entity := f.Published(t, f.StrictPolicy(t), assessmenttype.PracticalCode, 1)
			entity.Status = revision.Draft
			entity.PublishedAt = time.Time{}
			if tt.change != nil {
				tt.change(entity)
			}
			before := *entity
			err := entity.Publish(f.Registry(t), tt.languages, f.Now.Add(time.Second))
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
			if err != nil {
				if !reflect.DeepEqual(before, *entity) {
					t.Fatal("failed publication mutated revision")
				}
				return
			}
			if entity.Status != revision.Published || entity.Version != before.Version+1 || entity.PublishedAt.IsZero() {
				t.Fatal("publication metadata lost")
			}
			if err := entity.ReplaceDraft(revision.Configuration{}, nil, f.Now.Add(time.Minute)); !errors.Is(err, domain.ErrImmutable) {
				t.Fatal("published revision was editable")
			}
		})
	}
}

func TestRequirePublished(t *testing.T) {
	for _, tt := range []struct {
		name      string
		published bool
		want      error
	}{{"published", true, nil}, {"draft", false, domain.ErrNotPublished}} {
		t.Run(tt.name, func(t *testing.T) {
			entity := f.Published(t, f.StrictPolicy(t), assessmenttype.PracticalCode, 1)
			if !tt.published {
				entity.Status = revision.Draft
			}
			if err := entity.RequirePublished(); !errors.Is(err, tt.want) {
				t.Fatal(err)
			}
		})
	}
}

func TestTask(t *testing.T) {
	for _, tt := range []struct {
		name  string
		known bool
		want  error
	}{{"known", true, nil}, {"unknown", false, domain.ErrNotFound}} {
		t.Run(tt.name, func(t *testing.T) {
			entity := f.Published(t, f.StrictPolicy(t), assessmenttype.PracticalCode, 1)
			id := uuid.New()
			if tt.known {
				id = entity.Tasks[0].ID()
			}
			item, err := entity.Task(id)
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}
			if err == nil && item.ID() != id {
				t.Fatal("wrong task")
			}
		})
	}
}

func TestConfigurationRequireReady(t *testing.T) {
	for _, tt := range []struct {
		name      string
		threshold bool
		want      error
	}{{"zero threshold", true, nil}, {"unspecified threshold", false, domain.ErrNotReady}} {
		t.Run(tt.name, func(t *testing.T) {
			c := revision.Configuration{AssessmentType: assessmenttype.PracticalCode, ScoringPolicy: f.StrictPolicy(t), TimeLimit: 10 * time.Minute, PassingThreshold: score.Percentage(0), HasPassingThreshold: tt.threshold}
			if err := c.RequireReady(); !errors.Is(err, tt.want) {
				t.Fatal(err)
			}
		})
	}
}
