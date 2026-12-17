package task_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
)

func TestNew(t *testing.T) {
	for _, tc := range []struct {
		name      string
		maximum   uint64
		languages []string
		want      error
	}{
		{name: "valid", maximum: 100, languages: []string{"go", "c++"}}, {name: "draft languages omitted", maximum: 100},
		{name: "zero maximum", want: domain.ErrInvalid}, {name: "duplicate language", maximum: 100, languages: []string{"go", "go"}, want: domain.ErrInvalid},
		{name: "invalid language", maximum: 100, languages: []string{"Go Lang"}, want: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			item, err := task.New(uuid.New(), uuid.New(), " Task ", "", uuid.Nil, tc.maximum, 0, tc.languages)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v", err)
			}
			if err == nil {
				if item.Title() != "Task" {
					t.Fatal("title not normalized")
				}
				if len(tc.languages) > 0 {
					tc.languages[0] = "changed"
					exposed := item.Languages()
					if exposed[0] != "go" {
						t.Fatal("input alias")
					}
					exposed[0] = "changed"
					if item.Languages()[0] != "go" {
						t.Fatal("output alias")
					}
				}
			}
		})
	}
}

func TestRequireReady(t *testing.T) {
	for _, tc := range []struct {
		name, instructions string
		auto, file         bool
		supported          []string
		want               error
	}{
		{name: "automatic", instructions: "solve", auto: true, file: true, supported: []string{"go"}},
		{name: "manual without archive", instructions: "solve", supported: []string{"go"}},
		{name: "automatic missing archive", instructions: "solve", auto: true, supported: []string{"go"}, want: domain.ErrNotReady},
		{name: "empty instructions", file: true, supported: []string{"go"}, want: domain.ErrNotReady},
		{name: "runner does not support language", instructions: "solve", file: true, supported: []string{"rust"}, want: domain.ErrUnsupportedLanguage},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := uuid.Nil
			if tc.file {
				file = uuid.New()
			}
			item, err := task.New(uuid.New(), uuid.New(), "Task", tc.instructions, file, 100, 0, []string{"go"})
			if err != nil {
				t.Fatal(err)
			}
			if err = item.RequireReady(tc.auto, tc.supported); !errors.Is(err, tc.want) {
				t.Fatalf("error=%v", err)
			}
		})
	}
}

func TestRequireLanguage(t *testing.T) {
	for _, tc := range []struct {
		language string
		want     error
	}{{language: "go"}, {language: "rust", want: domain.ErrUnsupportedLanguage}, {language: "", want: domain.ErrUnsupportedLanguage}} {
		t.Run(tc.language, func(t *testing.T) {
			item, err := task.New(uuid.New(), uuid.New(), "Task", "solve", uuid.New(), 100, 0, []string{"go"})
			if err != nil {
				t.Fatal(err)
			}
			if err = item.RequireLanguage(tc.language); !errors.Is(err, tc.want) {
				t.Fatalf("error=%v", err)
			}
		})
	}
}
