package skillset

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestReplaceIsNormalizedAndAtomic(t *testing.T) {
	now := time.Now()
	s, _ := New(uuid.New(), now)
	if err := s.SetSkills([]Skill{{
		Key:         " Go ",
		DisplayName: "Go",
	}, {
		Key:         "go",
		DisplayName: "Other",
	}}, now); err == nil {
		t.Fatal("duplicate accepted")
	}

	if s.Version != 1 || len(s.Skills) != 0 {
		t.Fatal("failed replacement changed state")
	}

	skills := []Skill{{
		Key:         " Go ",
		DisplayName: "Go",
	}}
	if err := s.SetSkills(skills, now); err != nil {
		t.Fatal(err)
	}

	skills[0].Key = "changed"
	if s.Skills[0].Key != "go" {
		t.Fatal("input alias or failed normalization")
	}
}
