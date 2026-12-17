package review_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/testutil"
)

func TestNew(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		submitted, foreign, missing bool
		want                        error
	}{
		{name: "submitted", submitted: true}, {name: "before finalize", want: domain.ErrState}, {name: "unassigned", submitted: true, foreign: true, want: domain.ErrReviewerNotAssigned}, {name: "incomplete rubric", submitted: true, missing: true, want: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := testutil.Published(t, testutil.Rubric(t), assessmenttype.LiveCoding, 1)
			reviewer := uuid.New()
			current := testutil.Started(t, source, []uuid.UUID{reviewer})
			if tc.submitted {
				if err := current.Finalize(testutil.Now.Add(2 * time.Minute)); err != nil {
					t.Fatal(err)
				}
			}
			if tc.foreign {
				reviewer = uuid.New()
			}
			scores := []grading.ReviewScore{{CriterionKey: "correctness", Score: 9000}}
			if tc.missing {
				scores = nil
			}
			got, err := review.New(uuid.New(), current, source, reviewer, scores, "feedback", testutil.Now.Add(time.Hour))
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want=%v", err, tc.want)
			}
			if err == nil {
				scores[0].Score = 0
				if got.Scores[0].Score != 9000 || got.Version != 1 || got.Feedback != "feedback" {
					t.Fatal("review did not own scores")
				}
			}
		})
	}
}
