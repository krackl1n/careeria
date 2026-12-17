package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/template"
)

func TestTemplateList(t *testing.T) {
	for _, name := range []string{"stable cursor with equal timestamps and company scope"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			company := uuid.New()
			for range 3 {
				entity, err := template.New(uuid.New(), company, "Paged", d.now)
				requireError(t, err, nil)
				requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.templates.Create(ctx, entity, uuid.New(), "hash") }), nil)
			}
			d.storedTemplate(t)
			first, err := d.templates.List(t.Context(), company, 2, nil)
			requireError(t, err, nil)
			if len(first.Templates) != 2 || first.Next == nil {
				t.Fatalf("first=%+v", first)
			}
			second, err := d.templates.List(t.Context(), company, 2, first.Next)
			requireError(t, err, nil)
			if len(second.Templates) != 1 || second.Next != nil {
				t.Fatalf("second=%+v", second)
			}
			for _, e := range first.Templates {
				if e.CompanyID != company || e.ID == second.Templates[0].ID {
					t.Fatal("wrong scope or duplicate page")
				}
			}
		})
	}
}
func TestRevisionList(t *testing.T) {
	for _, name := range []string{"ordinal pagination includes incomplete drafts"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			parent := d.storedTemplate(t)
			for ordinal := uint32(1); ordinal <= 3; ordinal++ {
				entity, err := revision.New(uuid.New(), parent.ID, ordinal, revision.Configuration{}, d.now)
				requireError(t, err, nil)
				requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.revisions.Create(ctx, entity, uuid.New(), "hash") }), nil)
			}
			first, err := d.revisions.List(t.Context(), parent.ID, 2, 0)
			requireError(t, err, nil)
			if len(first.Revisions) != 2 || first.NextOrdinal != 2 {
				t.Fatalf("first=%+v", first)
			}
			second, err := d.revisions.List(t.Context(), parent.ID, 2, first.NextOrdinal)
			requireError(t, err, nil)
			if len(second.Revisions) != 1 || second.Revisions[0].Ordinal != 1 || second.NextOrdinal != 0 {
				t.Fatalf("second=%+v", second)
			}
		})
	}
}
func TestSubmissionList(t *testing.T) {
	for _, name := range []string{"report pagination and session scope"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			source := d.published(t, false)
			current := d.started(t, source, nil)
			for range 3 {
				d.pending(t, current, source)
			}
			first, err := d.submissions.List(t.Context(), current.ID, 2, nil)
			requireError(t, err, nil)
			if len(first.Submissions) != 2 || first.Next == nil {
				t.Fatalf("first=%+v", first)
			}
			second, err := d.submissions.List(t.Context(), current.ID, 2, first.Next)
			requireError(t, err, nil)
			if len(second.Submissions) != 1 || second.Next != nil {
				t.Fatalf("second=%+v", second)
			}
			empty, err := d.submissions.List(t.Context(), uuid.New(), 2, nil)
			requireError(t, err, nil)
			if len(empty.Submissions) != 0 {
				t.Fatal("leaked another session")
			}
		})
	}
}
func TestAssessmentViewListAssigned(t *testing.T) {
	for _, name := range []string{"candidate status filters and many-to-one joins"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			source := d.published(t, true)
			candidate := uuid.New()
			for range 3 {
				current, err := session.Assign(uuid.New(), source, candidate, uuid.New(), []uuid.UUID{uuid.New(), uuid.New()}, d.now.AddDate(0, 0, 1), d.now)
				requireError(t, err, nil)
				requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.sessions.Create(ctx, current, uuid.New(), "hash") }), nil)
			}
			first, err := d.views.ListAssigned(t.Context(), candidate, []session.Status{session.Scheduled}, 2, nil)
			requireError(t, err, nil)
			if len(first.Assessments) != 2 || first.Next == nil {
				t.Fatalf("first=%+v", first)
			}
			second, err := d.views.ListAssigned(t.Context(), candidate, nil, 2, first.Next)
			requireError(t, err, nil)
			if len(second.Assessments) != 1 || second.Next != nil {
				t.Fatalf("second=%+v", second)
			}
			empty, err := d.views.ListAssigned(t.Context(), candidate, []session.Status{session.Evaluated}, 2, nil)
			requireError(t, err, nil)
			if len(empty.Assessments) != 0 {
				t.Fatal("status filter ignored")
			}
			empty, err = d.views.ListAssigned(t.Context(), uuid.New(), nil, 2, nil)
			requireError(t, err, nil)
			if len(empty.Assessments) != 0 {
				t.Fatal("candidate scope ignored")
			}
		})
	}
}
