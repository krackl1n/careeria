package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
	filedomain "github.com/krackl1n/careeria/services/file/internal/domain/file"
)

func TestFileGuard(t *testing.T) {
	for _, tc := range []struct {
		name        string
		bindingWins bool
	}{{"binding retains file", true}, {"cleanup prevents binding", false}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			f := d.storedFile(t)
			bindFile, err := d.files.GetByID(t.Context(), f.ID)
			requireError(t, err, nil)
			cleanupFile, err := d.files.GetByID(t.Context(), f.ID)
			requireError(t, err, nil)
			b := d.newBinding(t, f.ID, "candidate")
			job, err := cleanup.New(uuid.New(), f.ID, uuid.New(), "UNREFERENCED", d.now, d.now)
			requireError(t, err, nil)
			requireError(t, bindFile.GuardBindingChange(1, d.now), nil)
			requireError(t, cleanupFile.BeginDeleting(0, false, d.now), nil)
			bind := func(ctx context.Context) error {
				if err := d.files.Update(ctx, bindFile, 1); err != nil {
					return err
				}
				return d.bindings.Create(ctx, b)
			}
			remove := func(ctx context.Context) error {
				if err := d.files.Update(ctx, cleanupFile, 1); err != nil {
					return err
				}
				return d.jobs.Create(ctx, job)
			}
			first, second := remove, bind
			if tc.bindingWins {
				first, second = bind, remove
			}
			requireError(t, d.tx.Do(t.Context(), first), nil)
			requireError(t, d.tx.Do(t.Context(), second), domain.ErrConflict)
			got, err := d.files.GetByID(t.Context(), f.ID)
			requireError(t, err, nil)
			if got.Version != 2 {
				t.Fatalf("version = %d", got.Version)
			}
			if tc.bindingWins {
				holding, err := d.bindings.CountHoldingMany(t.Context(), []uuid.UUID{f.ID})
				requireError(t, err, nil)
				requireError(t, got.BeginDeleting(holding[f.ID], false, d.now), domain.ErrRetained)
				_, err = d.jobs.GetByID(t.Context(), job.ID)
				requireError(t, err, domain.ErrNotFound)
			} else {
				if got.State != filedomain.Deleting {
					t.Fatalf("state = %s", got.State)
				}
				requireError(t, got.GuardBindingChange(got.Version, d.now), domain.ErrState)
				_, err = d.bindings.GetByID(t.Context(), b.ID)
				requireError(t, err, domain.ErrNotFound)
			}
		})
	}
}
