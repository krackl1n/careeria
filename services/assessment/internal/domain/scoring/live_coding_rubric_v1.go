package scoring

import (
	"time"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/evaluation"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
)

type LiveCodingRubricV1 struct{}

func (LiveCodingRubricV1) Kind() grading.Kind { return grading.LiveCodingRubric }
func (LiveCodingRubricV1) Version() string    { return "v1" }

func (LiveCodingRubricV1) Calculate(current *session.Session, source *revision.Revision, attempts []*submission.Submission, reviews []*review.Review, now time.Time) (evaluation.Result, error) {
	c, err := prepareCalculation(current, source, attempts, reviews, grading.LiveCodingRubric, now)
	if err != nil {
		return evaluation.Result{}, err
	}
	return c.result(c.manual, false)
}
