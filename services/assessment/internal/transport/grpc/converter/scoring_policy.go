package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
)

func criteria(values []*pb.ScoringCriterionInput) []grading.Criterion {
	result := make([]grading.Criterion, len(values))
	for i, value := range values {
		result[i] = grading.Criterion{
			Key:    value.GetKey(),
			Title:  value.GetTitle(),
			Weight: score.Percentage(value.GetWeightBasisPoints()),
		}
	}

	return result
}

func scoringPolicy(input *pb.ScoringPolicyInput) (grading.Policy, error) {
	if input == nil {
		return grading.Policy{}, nil
	}

	version := input.GetAlgorithmVersion()
	var policy grading.Policy
	var err error
	switch strategy := input.GetStrategy().(type) {
	case *pb.ScoringPolicyInput_StrictAuto:
		policy, err = grading.NewStrictAuto(version)
	case *pb.ScoringPolicyInput_Weighted:
		value := strategy.Weighted
		policy, err = grading.NewWeighted(
			version,
			score.Percentage(value.GetAutomaticWeightBasisPoints()),
			score.Percentage(value.GetManualWeightBasisPoints()),
			criteria(value.GetCriteria()),
		)
	case *pb.ScoringPolicyInput_LiveCodingRubric:
		policy, err = grading.NewLiveCodingRubric(version, criteria(strategy.LiveCodingRubric.GetCriteria()))
	default:
		return grading.Policy{}, status.Error(codes.InvalidArgument, "scoring strategy is required")
	}
	if err != nil {
		return grading.Policy{}, status.Error(codes.InvalidArgument, "invalid scoring policy")
	}

	return policy, nil
}

func protoCriteria(values []grading.Criterion) []*pb.ScoringCriterion {
	result := make([]*pb.ScoringCriterion, len(values))
	for i, value := range values {
		result[i] = &pb.ScoringCriterion{
			Key:               value.Key,
			Title:             value.Title,
			WeightBasisPoints: uint32(value.Weight),
		}
	}

	return result
}

func protoScoringPolicy(policy grading.Policy) (*pb.ScoringPolicy, error) {
	if !policy.Configured() {
		return nil, nil
	}

	result := &pb.ScoringPolicy{AlgorithmVersion: policy.AlgorithmVersion()}
	switch policy.Kind() {
	case grading.StrictAuto:
		result.Strategy = &pb.ScoringPolicy_StrictAuto{StrictAuto: &pb.StrictAutoScoring{}}
	case grading.Weighted:
		result.Strategy = &pb.ScoringPolicy_Weighted{
			Weighted: &pb.WeightedScoring{
				AutomaticWeightBasisPoints: uint32(policy.AutomaticWeight()),
				ManualWeightBasisPoints:    uint32(policy.ManualWeight()),
				Criteria:                   protoCriteria(policy.Criteria()),
			},
		}
	case grading.LiveCodingRubric:
		result.Strategy = &pb.ScoringPolicy_LiveCodingRubric{
			LiveCodingRubric: &pb.LiveCodingRubric{Criteria: protoCriteria(policy.Criteria())},
		}
	default:
		return nil, status.Error(codes.Internal, "unknown scoring policy")
	}

	return result, nil
}
