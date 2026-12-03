package resumeversion

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCancellationIsTerminal(t *testing.T) {
	now := time.Now()
	a, err := New(uuid.New(), uuid.New(), uuid.New(), 1, "hash", "resume.pdf", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.MarkReady(1, Metadata{MIMEType: "application/pdf", SizeBytes: 10, Checksum: "hash"}, now); err == nil {
		t.Fatal("ready before checking")
	}
	if err := a.BindFile(1, uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	if err := a.StartChecking(2, now); err != nil {
		t.Fatal(err)
	}
	if err := a.Cancel(3, now); err != nil {
		t.Fatal(err)
	}
	if err := a.MarkReady(4, Metadata{MIMEType: "application/pdf", SizeBytes: 10, Checksum: "hash"}, now); err == nil {
		t.Fatal("late response revived cancelled attempt")
	}
	if a.Snapshot().Status != Cancelled {
		t.Fatal("cancelled status changed")
	}
}
func TestReadyMetadataCannotChange(t *testing.T) {
	now := time.Now()
	a, _ := New(uuid.New(), uuid.New(), uuid.New(), 1, "hash", "resume.pdf", now)
	file := uuid.New()
	_ = a.BindFile(1, file, now)
	_ = a.StartChecking(2, now)
	if err := a.MarkReady(3, Metadata{MIMEType: "application/pdf", SizeBytes: 10, Checksum: "hash"}, now); err != nil {
		t.Fatal(err)
	}
	if err := a.BindFile(4, uuid.New(), now); err == nil {
		t.Fatal("ready file changed")
	}
	s := a.Snapshot()
	s.Verified.SizeBytes = 0
	*s.FileID = uuid.Nil
	if a.Snapshot().Verified.SizeBytes != 10 || *a.Snapshot().FileID != file {
		t.Fatal("snapshot leaks state")
	}
	if err := a.Cancel(4, now); err == nil {
		t.Fatal("cancelled READY attempt")
	}
}
