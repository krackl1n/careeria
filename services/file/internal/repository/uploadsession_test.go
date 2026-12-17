package repository_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	session "github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func TestSessionCreate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*session.Session)
		want   error
	}{
		{"matching binding", func(*session.Session) {}, nil},
		{"foreign file", func(s *session.Session) { s.FileID = uuid.New() }, repository.ErrInvalid},
		{"foreign caller", func(s *session.Session) { s.CallerService = "hiring" }, repository.ErrInvalid},
		{"missing binding", func(s *session.Session) { s.InitialBindingID = uuid.New() }, repository.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			f := d.storedFile(t)
			b := d.newBinding(t, f.ID, "candidate")
			requireError(t, d.bindings.Create(t.Context(), b), nil)
			s := d.newSession(t, b)
			tc.change(s)
			requireError(t, d.sessions.Create(t.Context(), s), tc.want)
			if tc.want != nil {
				return
			}
			other := d.newBinding(t, f.ID, "candidate")
			requireError(t, d.bindings.Create(t.Context(), other), nil)
			duplicate := d.newSession(t, other)
			requireError(t, d.sessions.Create(t.Context(), duplicate), domain.ErrAlreadyExists)
			id, err := d.sessions.FindBeginOperation(t.Context(), s.CallerService, s.BeginOperationID)
			requireError(t, err, nil)
			if id != s.ID {
				t.Fatalf("operation points to %s, want %s", id, s.ID)
			}
			_, err = d.sessions.FindBeginOperation(t.Context(), "hiring", s.BeginOperationID)
			requireError(t, err, domain.ErrNotFound)
			otherFile := d.storedFile(t)
			foreign := d.newBinding(t, otherFile.ID, "hiring")
			requireError(t, d.bindings.Create(t.Context(), foreign), nil)
			foreignSession := d.newSession(t, foreign)
			foreignSession.BeginOperationID = s.BeginOperationID
			requireError(t, d.sessions.Create(t.Context(), foreignSession), nil)
		})
	}
}

func TestSessionUpdate(t *testing.T) {
	for _, tc := range []struct {
		name     string
		complete bool
	}{{"cancel", false}, {"complete", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			f := d.storedFile(t)
			b := d.newBinding(t, f.ID, "candidate")
			requireError(t, d.bindings.Create(t.Context(), b), nil)
			s := d.newSession(t, b)
			requireError(t, d.sessions.Create(t.Context(), s), nil)
			requireError(t, s.Initialize("multipart-1", d.now), nil)
			requireError(t, d.sessions.Update(t.Context(), s, 1), nil)
			requireError(t, s.RecordWriteGrant(d.now.Add(30*time.Minute), d.now), nil)
			requireError(t, d.sessions.Update(t.Context(), s, 2), nil)
			requireError(t, s.RecordWriteGrant(d.now.Add(15*time.Minute), d.now), nil)
			requireError(t, d.sessions.Update(t.Context(), s, 3), nil)
			if tc.complete {
				requireError(t, s.StartCompletion(d.now), nil)
				requireError(t, d.sessions.Update(t.Context(), s, 4), nil)
				requireError(t, s.Complete(d.now), nil)
				requireError(t, d.sessions.Update(t.Context(), s, 5), nil)
			} else {
				requireError(t, s.Cancel(d.now), nil)
				requireError(t, d.sessions.Update(t.Context(), s, 4), nil)
			}
			got, err := d.sessions.GetByID(t.Context(), s.ID)
			requireError(t, err, nil)
			if !reflect.DeepEqual(got, s) {
				t.Fatalf("session = %#v, want %#v", got, s)
			}
			requireError(t, d.sessions.Update(t.Context(), s, 1), domain.ErrConflict)
			before := s.Version
			s.Version++
			s.MultipartUploadID = "replacement"
			requireError(t, d.sessions.Update(t.Context(), s, before), domain.ErrConflict)
		})
	}
}

func TestSessionWriteHorizons(t *testing.T) {
	for _, tc := range []struct {
		name  string
		empty bool
	}{{"historical maximum", false}, {"empty", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			f := d.storedFile(t)
			b := d.newBinding(t, f.ID, "candidate")
			requireError(t, d.bindings.Create(t.Context(), b), nil)
			s := d.newSession(t, b)
			requireError(t, d.sessions.Create(t.Context(), s), nil)
			requireError(t, s.Cancel(d.now), nil)
			requireError(t, d.sessions.Update(t.Context(), s, 1), nil)
			b2 := d.newBinding(t, f.ID, "candidate")
			requireError(t, d.bindings.Create(t.Context(), b2), nil)
			s2 := d.newSession(t, b2)
			s2.ExpiresAt = d.now.Add(10 * time.Minute)
			requireError(t, d.sessions.Create(t.Context(), s2), nil)
			ids := []uuid.UUID{f.ID, uuid.New()}
			if tc.empty {
				ids = nil
			}
			got, err := d.sessions.WriteHorizons(t.Context(), ids)
			requireError(t, err, nil)
			if tc.empty {
				if len(got) != 0 {
					t.Fatal(got)
				}
				return
			}
			if len(got) != 1 || !got[f.ID].Equal(s.ExpiresAt) {
				t.Fatalf("horizons = %v", got)
			}
		})
	}
}

func TestSessionLockQueues(t *testing.T) {
	for _, tc := range []struct {
		name    string
		expired bool
	}{{"expired", true}, {"reconcile", false}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			f := d.storedFile(t)
			b := d.newBinding(t, f.ID, "candidate")
			requireError(t, d.bindings.Create(t.Context(), b), nil)
			s := d.newSession(t, b)
			requireError(t, d.sessions.Create(t.Context(), s), nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				var got []*session.Session
				var err error
				if tc.expired {
					got, err = d.sessions.LockExpired(ctx, s.ExpiresAt, 10)
				} else {
					got, err = d.sessions.LockReconcile(ctx, d.now, 10)
				}
				if err != nil {
					return err
				}
				if len(got) != 1 || got[0].ID != s.ID {
					t.Fatalf("queue = %v", got)
				}
				return nil
			}), nil)
		})
	}
}
