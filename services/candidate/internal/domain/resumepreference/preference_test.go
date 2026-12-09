package resumepreference

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func primaryFixture(t *testing.T) (*Preference, *resume.Resume, *resumeversion.Version) {
	t.Helper()
	now := time.Now()
	cid := uuid.New()
	r, err := resume.New(uuid.New(), cid, "CV", "en", now)
	if err != nil {
		t.Fatal(err)
	}
	v, err := resumeversion.New(uuid.New(), r.ID, uuid.New(), 1, "hash", "cv.pdf", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := v.BindFile(uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	if err := v.StartChecking(now); err != nil {
		t.Fatal(err)
	}
	if err := v.MarkReady(resumeversion.Metadata{
		MIMEType:  "application/pdf",
		SizeBytes: 10,
		Checksum:  "hash",
	}, now); err != nil {
		t.Fatal(err)
	}
	if err := r.ActivateVersion(v, now); err != nil {
		t.Fatal(err)
	}
	p, err := New(cid, now)
	if err != nil {
		t.Fatal(err)
	}
	return p, r, v
}

func TestSetPrimary(t *testing.T) {
	for _, tc := range []struct {
		name       string
		foreign    bool
		deleted    bool
		unfinished bool
		valid      bool
	}{
		{
			name:  "owned active ready",
			valid: true,
		},
		{
			name:    "foreign",
			foreign: true,
		},
		{
			name:    "deleted",
			deleted: true,
		},
		{
			name:       "unfinished",
			unfinished: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, r, v := primaryFixture(t)
			if tc.foreign {
				p.CandidateID = uuid.New()
			}
			if tc.deleted {
				if err := r.Delete(r.UpdatedAt); err != nil {
					t.Fatal(err)
				}
			}
			if tc.unfinished {
				v.Status = resumeversion.Uploading
			}
			before := *p
			err := p.SetPrimary(r, v, p.UpdatedAt)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil && !reflect.DeepEqual(before, *p) {
				t.Fatal("invalid primary changed preference")
			}
			if err == nil && (p.PrimaryResumeID == nil || *p.PrimaryResumeID != r.ID) {
				t.Fatal("primary lost")
			}
		})
	}
}

func TestClear(t *testing.T) {
	for _, tc := range []struct {
		name     string
		selected bool
		advance  bool
	}{
		{
			"selected",
			true,
			true,
		},
		{
			"absent",
			false,
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, r, v := primaryFixture(t)
			if tc.selected {
				if err := p.SetPrimary(r, v, p.UpdatedAt); err != nil {
					t.Fatal(err)
				}
			}
			before := p.Version
			if err := p.Clear(p.UpdatedAt); err != nil {
				t.Fatal(err)
			}
			if p.PrimaryResumeID != nil || (p.Version > before) != tc.advance {
				t.Fatal("clear preference failed")
			}
		})
	}
}
