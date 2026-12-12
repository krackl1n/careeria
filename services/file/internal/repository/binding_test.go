package repository_test

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	binding "github.com/krackl1n/careeria/services/file/internal/domain/binding"
)

func TestBindingUpdate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		active bool
	}{{"pending release", false}, {"active release", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			f := d.storedFile(t)
			b := d.newBinding(t, f.ID, "candidate")
			requireError(t, d.bindings.Create(t.Context(), b), nil)
			id, err := d.bindings.FindResource(t.Context(), f.ID, b.OwnerService, b.ResourceType, b.ResourceID)
			requireError(t, err, nil)
			if id != b.ID {
				t.Fatalf("resource points to %s", id)
			}
			id, err = d.bindings.FindBindOperation(t.Context(), b.OwnerService, b.BindOperationID)
			requireError(t, err, nil)
			if id != b.ID {
				t.Fatalf("operation points to %s", id)
			}
			_, err = d.bindings.FindBindOperation(t.Context(), "hiring", b.BindOperationID)
			requireError(t, err, domain.ErrNotFound)
			before := b.Version
			if tc.active {
				requireError(t, b.Activate(d.now), nil)
				requireError(t, d.bindings.Update(t.Context(), b, before), nil)
				before = b.Version
			}
			_, err = b.Release(b.OwnerService, uuid.New(), d.now)
			requireError(t, err, nil)
			requireError(t, d.bindings.Update(t.Context(), b, before), nil)
			got, err := d.bindings.GetByID(t.Context(), b.ID)
			requireError(t, err, nil)
			if !reflect.DeepEqual(got, b) {
				t.Fatalf("binding = %#v, want %#v", got, b)
			}
			id, err = d.bindings.FindReleaseOperation(t.Context(), b.OwnerService, b.ReleaseOperationID)
			requireError(t, err, nil)
			if id != b.ID {
				t.Fatalf("release points to %s", id)
			}
			before = b.Version
			b.Version++
			b.Status = binding.Active
			b.ReleaseOperationID = uuid.Nil
			b.ReleasedAt = d.now.AddDate(-1, 0, 0)
			requireError(t, d.bindings.Update(t.Context(), b, before), domain.ErrConflict)
			replacement := d.newBinding(t, f.ID, "candidate")
			replacement.ResourceID = b.ResourceID
			requireError(t, d.bindings.Create(t.Context(), replacement), domain.ErrAlreadyExists)
		})
	}
}

func TestBindingCountHoldingMany(t *testing.T) {
	for _, tc := range []struct {
		name  string
		empty bool
	}{{"pending and active", false}, {"empty", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			f := d.storedFile(t)
			for _, status := range []binding.Status{binding.Pending, binding.Active, binding.Released} {
				b := d.newBinding(t, f.ID, "candidate")
				requireError(t, d.bindings.Create(t.Context(), b), nil)
				switch status {
				case binding.Active:
					requireError(t, b.Activate(d.now), nil)
					requireError(t, d.bindings.Update(t.Context(), b, 1), nil)
				case binding.Released:
					_, err := b.Release(b.OwnerService, uuid.New(), d.now)
					requireError(t, err, nil)
					requireError(t, d.bindings.Update(t.Context(), b, 1), nil)
				}
			}
			missing := uuid.New()
			ids := []uuid.UUID{f.ID, f.ID, missing}
			if tc.empty {
				ids = nil
			}
			got, err := d.bindings.CountHoldingMany(t.Context(), ids)
			requireError(t, err, nil)
			if tc.empty {
				if len(got) != 0 {
					t.Fatal(got)
				}
				return
			}
			if len(got) != 2 || got[f.ID] != 2 || got[missing] != 0 {
				t.Fatalf("counts = %v", got)
			}
			all, err := d.bindings.ListByFile(t.Context(), f.ID)
			requireError(t, err, nil)
			if len(all) != 3 {
				t.Fatalf("bindings = %d", len(all))
			}
		})
	}
}
