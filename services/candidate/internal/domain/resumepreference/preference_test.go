package resumepreference

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func TestPrimaryRequiresOwnedActiveReadyResume(t *testing.T) {
	now := time.Now()
	cid := uuid.New()
	r, _ := resume.New(uuid.New(), cid, "CV", "en", now)
	v, _ := resumeversion.New(uuid.New(), r.Snapshot().ID, uuid.New(), 1, "hash", "cv.pdf", now)
	p, _ := New(cid, now)
	if err := r.ActivateVersion(1, v, now); err == nil {
		t.Fatal("activated unfinished version")
	}
	_ = v.BindFile(1, uuid.New(), now)
	_ = v.StartChecking(2, now)
	_ = v.MarkReady(3, resumeversion.Metadata{MIMEType: "application/pdf", SizeBytes: 10, Checksum: "hash"}, now)
	if err := r.ActivateVersion(1, v, now); err != nil {
		t.Fatal(err)
	}
	foreign, _ := New(uuid.New(), now)
	if err := foreign.SetPrimary(1, r, v, now); err == nil {
		t.Fatal("selected foreign resume")
	}
	if err := p.SetPrimary(1, r, v, now); err != nil {
		t.Fatal(err)
	}
	_ = r.Delete(2, now)
	if err := p.SetPrimary(2, r, v, now); err == nil {
		t.Fatal("selected deleted resume")
	}
	if err := p.Clear(2, now); err != nil || p.Snapshot().PrimaryResumeID != nil {
		t.Fatal("clear preference failed")
	}
}
