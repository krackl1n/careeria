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

	if err := a.MarkReady(Metadata{
		MIMEType:  "application/pdf",
		SizeBytes: 10,
		Checksum:  "hash",
	}, now); err == nil {
		t.Fatal("ready before checking")
	}

	if err := a.BindFile(uuid.New(), now); err != nil {
		t.Fatal(err)
	}

	if err := a.StartChecking(now); err != nil {
		t.Fatal(err)
	}

	if err := a.Cancel(now); err != nil {
		t.Fatal(err)
	}

	if err := a.MarkReady(Metadata{
		MIMEType:  "application/pdf",
		SizeBytes: 10,
		Checksum:  "hash",
	}, now); err == nil {
		t.Fatal("late response revived cancelled attempt")
	}

	if a.Status != Cancelled {
		t.Fatal("cancelled status changed")
	}
}

func TestReadyMetadataCannotChange(t *testing.T) {
	now := time.Now()
	a, _ := New(uuid.New(), uuid.New(), uuid.New(), 1, "hash", "resume.pdf", now)
	file := uuid.New()
	_ = a.BindFile(file, now)
	_ = a.StartChecking(now)
	if err := a.MarkReady(Metadata{
		MIMEType:  "application/pdf",
		SizeBytes: 10,
		Checksum:  "hash",
	}, now); err != nil {
		t.Fatal(err)
	}

	if err := a.BindFile(uuid.New(), now); err == nil {
		t.Fatal("ready file changed")
	}

	if a.Verified.SizeBytes != 10 || *a.FileID != file {
		t.Fatal("ready metadata changed")
	}

	if err := a.Cancel(now); err == nil {
		t.Fatal("cancelled READY attempt")
	}
}
