package repository_test

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func TestCheckCreate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		version string
		want    error
	}{{"pinned", "object-v1", nil}, {"foreign object", "object-v2", repository.ErrInvalid}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			f := d.storedFile(t)
			requireError(t, f.BeginChecking("object-v1", d.now), nil)
			requireError(t, d.files.Update(t.Context(), f, 1), nil)
			c, err := check.New(uuid.New(), f.ID, uuid.New(), check.Antivirus, tc.version, d.now)
			requireError(t, err, nil)
			requireError(t, d.checks.Create(t.Context(), c), tc.want)
			if tc.want != nil {
				return
			}
			id, err := d.checks.FindCheckOperation(t.Context(), c.OperationID)
			requireError(t, err, nil)
			if id != c.ID {
				t.Fatalf("operation points to %s", id)
			}
			other, err := check.New(uuid.New(), f.ID, uuid.New(), check.Antivirus, tc.version, d.now)
			requireError(t, err, nil)
			requireError(t, d.checks.Create(t.Context(), other), domain.ErrAlreadyExists)
		})
	}
}

func TestCheckUpdate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		outcome check.Status
		code    string
	}{
		{"passed", check.Passed, ""},
		{"scanner unavailable", check.Error, "SCANNER_UNAVAILABLE"},
		{"rejected", check.Failed, "CONTENT_REJECTED"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			f := d.storedFile(t)
			requireError(t, f.BeginChecking("object-v1", d.now), nil)
			requireError(t, d.files.Update(t.Context(), f, 1), nil)
			c, err := check.New(uuid.New(), f.ID, uuid.New(), check.Antivirus, f.StorageVersionID, d.now)
			requireError(t, err, nil)
			requireError(t, d.checks.Create(t.Context(), c), nil)
			requireError(t, c.Start(d.now), nil)
			requireError(t, d.checks.Update(t.Context(), c, check.Pending), nil)
			requireError(t, d.checks.Update(t.Context(), c, check.Pending), domain.ErrConflict)
			requireError(t, c.Finish(tc.outcome, tc.code, d.now), nil)
			requireError(t, d.checks.Update(t.Context(), c, check.Running), nil)
			got, err := d.checks.GetByID(t.Context(), c.ID)
			requireError(t, err, nil)
			if !reflect.DeepEqual(got, c) {
				t.Fatalf("check = %#v, want %#v", got, c)
			}
			c.Status = check.Running
			c.CompletedAt = d.now
			requireError(t, d.checks.Update(t.Context(), c, tc.outcome), domain.ErrConflict)
		})
	}
}

func TestCheckListLatest(t *testing.T) {
	for _, kind := range []check.Type{check.MIME, check.Antivirus} {
		t.Run(string(kind), func(t *testing.T) {
			d := newDatabase(t)
			f := d.storedFile(t)
			requireError(t, f.BeginChecking("object-v1", d.now), nil)
			requireError(t, d.files.Update(t.Context(), f, 1), nil)
			var latest *check.Check
			for _, outcome := range []check.Status{check.Error, check.Passed} {
				c, err := check.New(uuid.New(), f.ID, uuid.New(), kind, f.StorageVersionID, d.now)
				requireError(t, err, nil)
				requireError(t, d.checks.Create(t.Context(), c), nil)
				requireError(t, c.Start(d.now), nil)
				requireError(t, d.checks.Update(t.Context(), c, check.Pending), nil)
				code := ""
				if outcome == check.Error {
					code = "SCANNER_UNAVAILABLE"
				}
				requireError(t, c.Finish(outcome, code, d.now), nil)
				requireError(t, d.checks.Update(t.Context(), c, check.Running), nil)
				latest = c
			}
			got, err := d.checks.ListLatest(t.Context(), f.ID, f.StorageVersionID)
			requireError(t, err, nil)
			if len(got) != 1 || !reflect.DeepEqual(got[0], latest) {
				t.Fatalf("latest checks = %v, want %#v", got, latest)
			}
		})
	}
}
