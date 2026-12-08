package profile

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func TestReviseFields(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fields  []PresentationField
		values  Presentation
		wantErr error
	}{
		{
			name:   "change headline",
			fields: []PresentationField{HeadlineField},
			values: Presentation{Headline: "new"},
		},
		{
			name:   "clear headline",
			fields: []PresentationField{HeadlineField},
		},
		{
			name:    "empty change",
			wantErr: domain.ErrInvalid,
		},
		{
			name:    "unknown field",
			fields:  []PresentationField{"other"},
			wantErr: domain.ErrInvalid,
		},
		{
			name:    "invalid name",
			fields:  []PresentationField{DisplayNameField},
			wantErr: domain.ErrInvalid,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			p, err := New(uuid.New(), uuid.New(), Presentation{
				DisplayName: "Name",
				Headline:    "old",
				About:       "preserve",
			}, now)
			if err != nil {
				t.Fatal(err)
			}
			before := *p
			err = p.ReviseFields(tc.fields, tc.values, now.Add(time.Second))
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error=%v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				if !reflect.DeepEqual(before, *p) {
					t.Fatal("invalid change mutated profile")
				}
				return
			}
			if p.Presentation.DisplayName != "Name" || p.Presentation.About != "preserve" || p.Presentation.Headline != tc.values.Headline || p.Version != before.Version+1 {
				t.Fatalf("partial change failed: %+v", p)
			}
		})
	}
}

func TestRegisterSectionChange(t *testing.T) {
	for _, tc := range []struct {
		name     string
		foreign  bool
		archived bool
		stale    bool
		want     error
	}{
		{name: "active owner"},
		{
			name:    "foreign owner",
			foreign: true,
			want:    domain.ErrNotFound,
		},
		{
			name:     "archived",
			archived: true,
			want:     domain.ErrState,
		},
		{
			name:  "stale version",
			stale: true,
			want:  domain.ErrConflict,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			actor := uuid.New()
			p, err := New(uuid.New(), actor, Presentation{DisplayName: "Name"}, now)
			if err != nil {
				t.Fatal(err)
			}
			if tc.archived {
				if err := p.Archive(now); err != nil {
					t.Fatal(err)
				}
			}
			expected := p.Version
			if tc.stale {
				expected++
			}
			if tc.foreign {
				actor = uuid.New()
			}
			before := *p
			err = p.RegisterSectionChange(actor, expected, now.Add(time.Second))
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
			if tc.want != nil && !reflect.DeepEqual(before, *p) {
				t.Fatal("rejected child mutation advanced root")
			}
			if tc.want == nil && p.Version != before.Version+1 {
				t.Fatal("child mutation did not advance root")
			}
		})
	}
}
