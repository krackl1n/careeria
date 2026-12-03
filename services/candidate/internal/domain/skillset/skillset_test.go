package skillset

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestReplaceIsNormalizedAndAtomic(t *testing.T) {
	now := time.Now()
	s, _ := New(uuid.New(), now)
	if err := s.Replace(1, []Skill{{Key: " Go ", DisplayName: "Go"}, {Key: "go", DisplayName: "Other"}}, now); err == nil {
		t.Fatal("duplicate accepted")
	}
	if s.Snapshot().Version != 1 || len(s.Snapshot().Skills) != 0 {
		t.Fatal("failed replacement changed state")
	}
	skills := []Skill{{Key: " Go ", DisplayName: "Go"}}
	if err := s.Replace(1, skills, now); err != nil {
		t.Fatal(err)
	}
	skills[0].Key = "changed"
	if s.Snapshot().Skills[0].Key != "go" {
		t.Fatal("input alias or failed normalization")
	}
}
