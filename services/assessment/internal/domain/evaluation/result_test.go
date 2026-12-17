package evaluation_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/evaluation"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
	"github.com/krackl1n/careeria/services/assessment/internal/testutil"
)

func TestNew(t *testing.T) {
	for _, tc := range []struct {
		name      string
		value     score.Percentage
		version   int64
		duplicate bool
		want      error
	}{
		{name: "valid", value: 10000, version: 2}, {name: "zero score", version: 2},
		{name: "out of range", value: 10001, version: 2, want: domain.ErrInvalid}, {name: "missing version", want: domain.ErrInvalid},
		{name: "duplicate evidence", version: 2, duplicate: true, want: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attemptID, reviewID := uuid.New(), uuid.New()
			attempts, reviews := []uuid.UUID{attemptID}, []uuid.UUID{reviewID}
			if tc.duplicate {
				attempts = append(attempts, attemptID)
			}
			result, err := evaluation.New(uuid.New(), uuid.New(), tc.version, tc.value, false, "v1", attempts, reviews, testutil.Now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want=%v", err, tc.want)
			}
			if err != nil {
				return
			}
			attempts[0], reviews[0] = uuid.Nil, uuid.Nil
			exposed := result.SubmissionIDs()
			if exposed[0] != attemptID || result.ReviewIDs()[0] != reviewID {
				t.Fatal("evidence aliases input")
			}
			exposed[0] = uuid.Nil
			if result.SubmissionIDs()[0] != attemptID {
				t.Fatal("evidence exposes internal slice")
			}
		})
	}
}
