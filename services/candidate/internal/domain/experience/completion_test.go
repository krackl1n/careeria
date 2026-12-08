package experience

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func TestExperienceFinish(t *testing.T) {
	now := time.Now().UTC()
	start := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name  string
		end   time.Time
		valid bool
	}{
		{
			"missing end",
			time.Time{},
			false,
		},
		{
			"end before start",
			time.Date(2023, time.January, 1, 0, 0, 0, 0, time.UTC),
			false,
		},
		{
			"valid end",
			time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
			true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entity, err := New(uuid.New(), uuid.New(), Employment{
				CompanyName: "Company",
				Title:       "Engineer",
				StartedOn:   start,
			}, now)
			if err != nil {
				t.Fatal(err)
			}
			err = entity.Finish(tt.end, now)
			if (err == nil) != tt.valid {
				t.Fatalf("unexpected completion result: %v", err)
			}
			if !tt.valid && (!errors.Is(err, domain.ErrInvalid) || entity.Version != 1) {
				t.Fatal("rejected completion changed entity or lost domain error")
			}
		})
	}
}
