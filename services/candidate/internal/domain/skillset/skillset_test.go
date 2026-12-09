package skillset

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSetSkills(t *testing.T) {
	for _, tc := range []struct {
		name   string
		skills []Skill
		want   []Skill
		valid  bool
	}{
		{
			name: "normalize",
			skills: []Skill{{
				Key:         " Go ",
				DisplayName: "Go",
			}},
			want: []Skill{{
				Key:         "go",
				DisplayName: "Go",
			}},
			valid: true,
		},
		{
			name:   "clear",
			skills: []Skill{},
			want:   []Skill{},
			valid:  true,
		},
		{
			name: "duplicate",
			skills: []Skill{
				{
					Key:         " Go ",
					DisplayName: "Go",
				},
				{
					Key:         "go",
					DisplayName: "Other",
				},
			},
		},
		{
			name:   "empty key",
			skills: []Skill{{DisplayName: "Go"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			s, err := New(uuid.New(), now)
			if err != nil {
				t.Fatal(err)
			}
			before := *s
			err = s.SetSkills(tc.skills, now)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil {
				if !reflect.DeepEqual(before, *s) {
					t.Fatal("failed replacement changed state")
				}
				return
			}
			if len(s.Skills) != len(tc.want) {
				t.Fatal("wrong skills count")
			}
			for i := range tc.want {
				if s.Skills[i] != tc.want[i] {
					t.Fatal("normalization failed")
				}
			}
			if len(tc.skills) > 0 {
				tc.skills[0].Key = "changed"
				if s.Skills[0].Key == "changed" {
					t.Fatal("input alias retained")
				}
			}
		})
	}
}
