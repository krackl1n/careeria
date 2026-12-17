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

type WeightedV1 struct{}

func (WeightedV1) Kind() grading.Kind { return grading.Weighted }
func (WeightedV1) Version() string    { return "v1" }

func (WeightedV1) Calculate(current *session.Session, source *revision.Revision, attempts []*submission.Submission, reviews []*review.Review, now time.Time) (evaluation.Result, error) {
	c, err := prepareCalculation(current, source, attempts, reviews, grading.Weighted, now)
	if err != nil {
		return evaluation.Result{}, err
	}
	automatic := new(big.Rat).Mul(c.automatic, new(big.Rat).SetInt64(int64(c.policy.AutomaticWeight())))
	manual := new(big.Rat).Mul(c.manual, new(big.Rat).SetInt64(int64(c.policy.ManualWeight())))
	value := new(big.Rat).Add(automatic, manual)
	value.Quo(value, new(big.Rat).SetInt64(int64(score.Full)))
	return c.result(value, false)
}
