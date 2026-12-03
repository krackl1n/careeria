package resume

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestVersionReservationAndTerminalDeletion(t *testing.T) {
	now := time.Now()
	r, err := New(uuid.New(), uuid.New(), "CV", "en", now)
	if err != nil {
		t.Fatal(err)
	}
	next, err := r.BeginVersion(1, 3, now)
	if err != nil || next != 4 || r.Snapshot().Version != 2 {
		t.Fatal("version reservation failed")
	}
	if err := r.Delete(2, now); err != nil {
		t.Fatal(err)
	}
	if _, err := r.BeginVersion(3, 4, now); err == nil {
		t.Fatal("deleted resume accepts uploads")
	}
	if err := r.Rename(3, "New title", now); err == nil {
		t.Fatal("renamed deleted resume")
	}
}
