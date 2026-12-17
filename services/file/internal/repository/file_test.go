package repository_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/domain/policy"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func TestFileCreate(t *testing.T) {
	for _, tc := range []struct {
		name     string
		rollback bool
	}{{"commit", false}, {"rollback", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			f := d.newFile(t)
			b := d.newBinding(t, f.ID, "candidate")
			s := d.newSession(t, b)
			aborted := errors.New("abort upload")
			err := d.tx.Do(t.Context(), func(ctx context.Context) error {
				if err := d.files.Create(ctx, f); err != nil {
					return err
				}
				if err := d.bindings.Create(ctx, b); err != nil {
					return err
				}
				if err := d.sessions.Create(ctx, s); err != nil {
					return err
				}
				if tc.rollback {
					return aborted
				}
				return nil
			})
			if tc.rollback {
				requireError(t, err, aborted)
				_, err = d.files.GetByID(t.Context(), f.ID)
				requireError(t, err, domain.ErrNotFound)
				_, err = d.bindings.GetByID(t.Context(), b.ID)
				requireError(t, err, domain.ErrNotFound)
				_, err = d.sessions.GetByID(t.Context(), s.ID)
				requireError(t, err, domain.ErrNotFound)
				return
			}
			requireError(t, err, nil)
			got, err := d.files.GetByID(t.Context(), f.ID)
			requireError(t, err, nil)
			if !reflect.DeepEqual(got, f) {
				t.Fatalf("file = %#v, want %#v", got, f)
			}
			gotBinding, err := d.bindings.GetByID(t.Context(), b.ID)
			requireError(t, err, nil)
			if !reflect.DeepEqual(gotBinding, b) {
				t.Fatalf("binding = %#v, want %#v", gotBinding, b)
			}
			gotSession, err := d.sessions.GetByID(t.Context(), s.ID)
			requireError(t, err, nil)
			if !reflect.DeepEqual(gotSession, s) {
				t.Fatalf("session = %#v, want %#v", gotSession, s)
			}
			requireError(t, d.files.Create(t.Context(), f), domain.ErrAlreadyExists)
		})
	}
}

func TestFileUpdate(t *testing.T) {
	for _, tc := range []struct {
		name      string
		changeKey bool
		stale     bool
	}{
		{name: "pinned version"}, {name: "immutable object key", changeKey: true}, {name: "stale version", stale: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			f := d.storedFile(t)
			requireError(t, f.BeginChecking("object-v1", d.now), nil)
			if tc.changeKey {
				f.StorageObjectKey = "other"
			}
			expected := int64(1)
			if tc.stale {
				expected = 2
				f.Version = 3
			}
			err := d.files.Update(t.Context(), f, expected)
			if tc.changeKey || tc.stale {
				requireError(t, err, domain.ErrConflict)
				return
			}
			requireError(t, err, nil)
			got, err := d.files.GetByID(t.Context(), f.ID)
			requireError(t, err, nil)
			if !reflect.DeepEqual(got, f) {
				t.Fatalf("file = %#v, want %#v", got, f)
			}
			f.StorageVersionID = "object-v2"
			f.Version++
			requireError(t, d.files.Update(t.Context(), f, 2), domain.ErrConflict)
		})
	}
}

func TestFileUpdateVerified(t *testing.T) {
	for _, tc := range []struct {
		name     string
		declared bool
	}{{"optional declaration", false}, {"declared metadata", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			f := d.newFile(t)
			actual := content.Metadata{MIMEType: "application/pdf", SizeBytes: 42, SHA256: strings.Repeat("a", 64)}
			if tc.declared {
				size := actual.SizeBytes
				f.Declared = content.Declaration{MIMEType: actual.MIMEType, SizeBytes: &size, SHA256: actual.SHA256}
			}
			requireError(t, d.files.Create(t.Context(), f), nil)
			requireError(t, f.BeginChecking("object-v1", d.now), nil)
			requireError(t, d.files.Update(t.Context(), f, 1), nil)
			var checks []*check.Check
			for _, kind := range []check.Type{check.MIME, check.Size, check.Checksum} {
				c, err := check.New(uuid.New(), f.ID, uuid.New(), kind, f.StorageVersionID, d.now)
				requireError(t, err, nil)
				requireError(t, c.Start(d.now), nil)
				requireError(t, c.Finish(check.Passed, "", d.now), nil)
				checks = append(checks, c)
			}
			p := policy.Content{MaxSizeBytes: 1024, AllowedMIMETypes: []string{"application/pdf"}}
			requireError(t, f.MarkReady(actual, checks, p, d.now), nil)
			requireError(t, d.files.Update(t.Context(), f, 2), nil)
			got, err := d.files.GetByID(t.Context(), f.ID)
			requireError(t, err, nil)
			if !reflect.DeepEqual(got, f) {
				t.Fatalf("file = %#v, want %#v", got, f)
			}
			requireError(t, f.BeginDeleting(0, false, d.now), nil)
			requireError(t, d.files.Update(t.Context(), f, 3), nil)
			requireError(t, f.MarkDeleted(d.now), nil)
			requireError(t, d.files.Update(t.Context(), f, 4), nil)
			got, err = d.files.GetByID(t.Context(), f.ID)
			requireError(t, err, nil)
			if !reflect.DeepEqual(got, f) {
				t.Fatalf("deleted file = %#v, want %#v", got, f)
			}

			before := f.Version
			f.Version++
			requireError(t, d.files.Update(t.Context(), f, before), domain.ErrConflict)
		})
	}
}

func TestFileGetMany(t *testing.T) {
	for _, tc := range []struct {
		name  string
		empty bool
	}{{"batch", false}, {"empty", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			a := d.storedFile(t)
			b := d.storedFile(t)
			ids := []uuid.UUID{a.ID, b.ID, a.ID, uuid.New()}
			want := 2
			if tc.empty {
				ids = nil
				want = 0
			}
			got, err := d.files.GetMany(t.Context(), ids)
			requireError(t, err, nil)
			if len(got) != want {
				t.Fatalf("got %d files, want %d", len(got), want)
			}
		})
	}
}

func TestRepositoryLocks(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  func(context.Context, *database) error
	}{
		{"file", func(ctx context.Context, d *database) error { _, err := d.files.Lock(ctx, uuid.New()); return err }},
		{"binding", func(ctx context.Context, d *database) error { _, err := d.bindings.Lock(ctx, uuid.New()); return err }},
		{"session", func(ctx context.Context, d *database) error { _, err := d.sessions.Lock(ctx, uuid.New()); return err }},
		{"check", func(ctx context.Context, d *database) error { _, err := d.checks.Lock(ctx, uuid.New()); return err }},
		{"cleanup", func(ctx context.Context, d *database) error { _, err := d.jobs.Lock(ctx, uuid.New()); return err }},
		{"due jobs", func(ctx context.Context, d *database) error {
			_, err := d.jobs.LockDue(ctx, time.Now(), 10)
			return err
		}},
		{"expired jobs", func(ctx context.Context, d *database) error {
			_, err := d.jobs.LockExpired(ctx, time.Now(), 10)
			return err
		}},
		{"expired sessions", func(ctx context.Context, d *database) error {
			_, err := d.sessions.LockExpired(ctx, time.Now(), 10)
			return err
		}},
		{"reconciliation", func(ctx context.Context, d *database) error {
			_, err := d.sessions.LockReconcile(ctx, time.Now(), 10)
			return err
		}},
		{"claims", func(ctx context.Context, d *database) error { return d.jobs.SaveClaims(ctx, nil) }},
		{"recoveries", func(ctx context.Context, d *database) error { return d.jobs.SaveExpired(ctx, nil) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			requireError(t, tc.run(t.Context(), d), repository.ErrTransactionRequired)
		})
	}
}

func TestFileGetByID(t *testing.T) {
	for _, tc := range []struct {
		name     string
		canceled bool
		want     error
	}{{"missing", false, domain.ErrNotFound}, {"canceled", true, context.Canceled}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tc.canceled {
				cancel()
			}
			_, err := d.files.GetByID(ctx, uuid.New())
			requireError(t, err, tc.want)
		})
	}
}
