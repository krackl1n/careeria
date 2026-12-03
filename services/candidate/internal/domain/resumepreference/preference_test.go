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
	v, _ := resumeversion.New(uuid.New(), r.ID, uuid.New(), 1, "hash", "cv.pdf", now)
	p, _ := New(cid, now)
	if err := r.ActivateVersion(v, now); err == nil {
		t.Fatal("activated unfinished version")
	}

	_ = v.BindFile(uuid.New(), now)
	_ = v.StartChecking(now)
	_ = v.MarkReady(resumeversion.Metadata{
		MIMEType:  "application/pdf",
		SizeBytes: 10,
		Checksum:  "hash",
	}, now)
	if err := r.ActivateVersion(v, now); err != nil {
		t.Fatal(err)
	}

	foreign, _ := New(uuid.New(), now)
	if err := foreign.SetPrimary(r, v, now); err == nil {
		t.Fatal("selected foreign resume")
	}

	if err := p.SetPrimary(r, v, now); err != nil {
		t.Fatal(err)
	}

	_ = r.Delete(now)
	if err := p.SetPrimary(r, v, now); err == nil {
		t.Fatal("selected deleted resume")
	}

	if err := p.Clear(now); err != nil || p.PrimaryResumeID != nil {
		t.Fatal("clear preference failed")
	}
}
