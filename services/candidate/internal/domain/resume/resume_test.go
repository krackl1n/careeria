package resume

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func TestBeginVersion(t *testing.T) {
	for _, tc := range []struct {
		name    string
		last    int32
		deleted bool
		want    int32
		wantErr error
	}{
		{
			"next ordinal",
			3,
			false,
			4,
			nil,
		},
		{
			"first ordinal",
			0,
			false,
			1,
			nil,
		},
		{
			"deleted",
			3,
			true,
			0,
			domain.ErrState,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			r, err := New(uuid.New(), uuid.New(), "CV", "en", now)
			if err != nil {
				t.Fatal(err)
			}
			if tc.deleted {
				if err := r.Delete(now); err != nil {
					t.Fatal(err)
				}
			}
			before := *r
			next, err := r.BeginVersion(tc.last, now)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error=%v, want %v", err, tc.wantErr)
			}
			if err == nil && (next != tc.want || r.Version != before.Version+1) {
				t.Fatal("ordinal reservation failed")
			}
			if err != nil && !reflect.DeepEqual(before, *r) {
				t.Fatal("rejected operation mutated resume")
			}
		})
	}
}

func TestDelete(t *testing.T) {
	for _, tc := range []struct {
		name    string
		deleted bool
		advance bool
		wantErr error
	}{
		{
			"active",
			false,
			true,
			nil,
		},
		{
			"already deleted",
			true,
			false,
			nil,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			r, err := New(uuid.New(), uuid.New(), "CV", "en", now)
			if err != nil {
				t.Fatal(err)
			}
			if tc.deleted {
				if err := r.Delete(now); err != nil {
					t.Fatal(err)
				}
			}
			before := *r
			err = r.Delete(now)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error=%v, want %v", err, tc.wantErr)
			}
			if err == nil && (r.Lifecycle != Deleted || (r.Version > before.Version) != tc.advance) {
				t.Fatal("wrong deletion state")
			}
			if err != nil && !reflect.DeepEqual(before, *r) {
				t.Fatal("rejected operation mutated resume")
			}
		})
	}
}

func TestRename(t *testing.T) {
	for _, tc := range []struct {
		name    string
		deleted bool
		title   string
		wantErr error
	}{
		{
			"active",
			false,
			"Other",
			nil,
		},
		{
			"deleted",
			true,
			"Other",
			domain.ErrState,
		},
		{
			"empty title",
			false,
			"",
			domain.ErrInvalid,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			r, err := New(uuid.New(), uuid.New(), "CV", "en", now)
			if err != nil {
				t.Fatal(err)
			}
			if tc.deleted {
				if err := r.Delete(now); err != nil {
					t.Fatal(err)
				}
			}
			before := *r
			err = r.Rename(tc.title, now)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error=%v, want %v", err, tc.wantErr)
			}
			if err == nil && r.Title != tc.title {
				t.Fatal("title lost")
			}
			if err != nil && !reflect.DeepEqual(before, *r) {
				t.Fatal("rejected operation mutated resume")
			}
		})
	}
}
