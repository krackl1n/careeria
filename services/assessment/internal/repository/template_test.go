package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/template"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func TestTemplateCreate(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		duplicate, missingTx bool
		want                 error
	}{
		{name: "new"}, {name: "duplicate id", duplicate: true, want: domain.ErrAlreadyExists}, {name: "transaction required", missingTx: true, want: repository.ErrTransactionRequired},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			entity, err := template.New(uuid.New(), uuid.New(), "Title", d.now)
			requireError(t, err, nil)
			key := uuid.New()
			save := func(ctx context.Context) error { return d.templates.Create(ctx, entity, key, "hash") }
			if tc.duplicate {
				requireError(t, d.tx.Do(t.Context(), save), nil)
			}
			if tc.missingTx {
				err = save(t.Context())
			} else {
				err = d.tx.Do(t.Context(), save)
			}
			requireError(t, err, tc.want)
			if err == nil {
				id, hash, err := d.requests.GetTemplate(t.Context(), key)
				requireError(t, err, nil)
				if id != entity.ID || hash != "hash" {
					t.Fatal("creation receipt not stored")
				}
			}
		})
	}
}
func TestTemplateUpdate(t *testing.T) {
	for _, tc := range []struct {
		name           string
		stale, foreign bool
		want           error
	}{
		{name: "rename and reserve revision"}, {name: "stale", stale: true, want: domain.ErrVersionConflict}, {name: "immutable company scope", foreign: true, want: domain.ErrVersionConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			entity := d.storedTemplate(t)
			expected := entity.Version
			requireError(t, entity.Rename("Renamed", d.now), nil)
			_, err := entity.ReserveRevision(d.now)
			requireError(t, err, nil)
			if tc.stale {
				expected = 2
			}
			if tc.foreign {
				entity.CompanyID = uuid.New()
			}
			err = d.tx.Do(t.Context(), func(ctx context.Context) error { return d.templates.Update(ctx, entity, expected) })
			requireError(t, err, tc.want)
			stored, err := d.templates.GetByID(t.Context(), entity.ID)
			requireError(t, err, nil)
			if tc.want == nil {
				if stored.Title != "Renamed" || stored.LastRevisionOrdinal != 2 || stored.Version != 3 {
					t.Fatalf("stored=%+v", stored)
				}
			} else if stored.Title != "Assessment" || stored.Version != 1 {
				t.Fatal("failed CAS modified aggregate")
			}
		})
	}
}
