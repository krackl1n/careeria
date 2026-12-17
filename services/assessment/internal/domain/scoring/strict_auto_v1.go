package scoring

import (
	"math/big"
	"time"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/evaluation"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
)

type StrictAutoV1 struct{}

func (StrictAutoV1) Kind() grading.Kind { return grading.StrictAuto }
func (StrictAutoV1) Version() string    { return "v1" }

func (StrictAutoV1) Calculate(current *session.Session, source *revision.Revision, attempts []*submission.Submission, reviews []*review.Review, now time.Time) (evaluation.Result, error) {
	c, err := prepareCalculation(current, source, attempts, reviews, grading.StrictAuto, now)
	if err != nil {
		return evaluation.Result{}, err
	}
	value := new(big.Rat)
	if c.allPassed {
		value.SetInt64(int64(score.Full))
	}
	return c.result(value, true)
}
