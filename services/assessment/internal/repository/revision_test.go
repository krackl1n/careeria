package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
)

func TestRevisionDraftRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name          string
		zeroThreshold bool
	}{{name: "incomplete draft"}, {name: "explicit zero threshold", zeroThreshold: true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			parent := d.storedTemplate(t)
			config := revision.Configuration{HasPassingThreshold: tc.zeroThreshold}
			entity, err := revision.New(uuid.New(), parent.ID, 1, config, d.now)
			requireError(t, err, nil)
			key := uuid.New()
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.revisions.Create(ctx, entity, key, "hash") }), nil)
			loaded, err := d.revisions.GetByID(t.Context(), entity.ID)
			requireError(t, err, nil)
			if loaded.Configuration.HasPassingThreshold != tc.zeroThreshold || loaded.Configuration.ScoringPolicy.Configured() || loaded.Configuration.TimeLimit != 0 {
				t.Fatalf("draft presence lost: %+v", loaded.Configuration)
			}
			item, err := task.New(uuid.New(), entity.ID, "Draft task", "", uuid.Nil, 100, 0, nil)
			requireError(t, err, nil)
			requireError(t, entity.ReplaceDraft(config, []task.Task{item}, d.now), nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.revisions.Update(ctx, entity, 1) }), nil)
			loaded, err = d.revisions.GetByID(t.Context(), entity.ID)
			requireError(t, err, nil)
			if len(loaded.Tasks) != 1 || loaded.Tasks[0].TestSuiteFileID() != uuid.Nil || len(loaded.Tasks[0].Languages()) != 0 {
				t.Fatal("incomplete draft task lost")
			}
			id, hash, err := d.requests.GetRevision(t.Context(), key)
			requireError(t, err, nil)
			if id != entity.ID || hash != "hash" {
				t.Fatal("revision receipt lost")
			}
		})
	}
}
func TestRevisionUpdatePublished(t *testing.T) {
	for _, name := range []string{"published root and children immutable"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			source := d.published(t, false)
			before := source.Version
			source.Version++
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.revisions.Update(ctx, source, before) }), domain.ErrImmutable)
			for _, query := range []string{
				"UPDATE public.template_revisions SET version=version+1 WHERE id=$1",
				"DELETE FROM public.assessment_tasks WHERE revision_id=$1",
				"INSERT INTO public.revision_criteria(revision_id,key,title,weight,position) VALUES($1,'quality','Quality',10000,0)",
			} {
				_, err := d.client.Executor(t.Context()).Exec(t.Context(), query, source.ID)
				if err == nil {
					t.Fatalf("published data changed: %s", query)
				}
			}
		})
	}
}
