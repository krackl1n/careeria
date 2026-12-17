package converter

import (
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/testutil"
)

func TestConfiguration(t *testing.T) {
	policy := &pb.ScoringPolicyInput{
		AlgorithmVersion: "v1",
		Strategy: &pb.ScoringPolicyInput_Weighted{Weighted: &pb.WeightedScoringInput{
			AutomaticWeightBasisPoints: 6000,
			ManualWeightBasisPoints:    4000,
			Criteria:                   []*pb.ScoringCriterionInput{{Key: "quality", Title: "Quality", WeightBasisPoints: 10000}},
		}},
	}
	for _, tc := range []struct {
		name  string
		input *pb.DraftRevisionInput
		want  codes.Code
	}{
		{name: "absent"},
		{name: "incomplete draft", input: &pb.DraftRevisionInput{}},
		{name: "explicit zero", input: &pb.DraftRevisionInput{PassingThresholdBasisPoints: proto.Uint32(0)}},
		{name: "weighted", input: &pb.DraftRevisionInput{
			TimeLimitMinutes: proto.Uint32(4320), PassingThresholdBasisPoints: proto.Uint32(8750), ScoringPolicy: policy,
		}},
		{name: "unknown type", input: &pb.DraftRevisionInput{AssessmentType: 9}, want: codes.InvalidArgument},
		{name: "missing strategy", input: &pb.DraftRevisionInput{ScoringPolicy: &pb.ScoringPolicyInput{}}, want: codes.InvalidArgument},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config, err := configuration(tc.input)
			if status.Code(err) != tc.want {
				t.Fatalf("configuration: %v", err)
			}
			if err != nil {
				return
			}

			draft, err := revision.New(uuid.New(), uuid.New(), 1, config, testutil.Now)
			if err != nil {
				t.Fatal(err)
			}
			result, err := protoRevision(draft)
			if err != nil {
				t.Fatal(err)
			}

			if (result.PassingThresholdBasisPoints != nil) != (tc.input != nil && tc.input.PassingThresholdBasisPoints != nil) ||
				result.GetPassingThresholdBasisPoints() != tc.input.GetPassingThresholdBasisPoints() ||
				(result.TimeLimitMinutes != nil) != (tc.input != nil && tc.input.TimeLimitMinutes != nil) ||
				result.GetTimeLimitMinutes() != tc.input.GetTimeLimitMinutes() {
				t.Fatal("optional draft fields did not round trip")
			}

			if tc.input.GetScoringPolicy() == nil {
				if result.GetScoringPolicy() != nil {
					t.Fatal("unexpected scoring policy")
				}
				return
			}
			weighted := result.GetScoringPolicy().GetWeighted()
			if weighted.GetAutomaticWeightBasisPoints() != 6000 || weighted.GetManualWeightBasisPoints() != 4000 ||
				len(weighted.GetCriteria()) != 1 || weighted.Criteria[0].GetWeightBasisPoints() != 10000 || weighted.Criteria[0].GetKey() != "quality" {
				t.Fatalf("weights changed: %v", weighted)
			}
		})
	}
}

func TestProtoMetrics(t *testing.T) {
	zero, peak := int64(0), int64(134217728)
	for _, tc := range []struct {
		name     string
		duration *int64
		memory   *int64
	}{
		{name: "unknown"},
		{name: "measured zero", duration: &zero},
		{name: "memory only", memory: &peak},
		{name: "both", duration: &zero, memory: &peak},
	} {
		t.Run(tc.name, func(t *testing.T) {
			metrics, err := submission.NewMetrics(tc.duration, tc.memory)
			if err != nil {
				t.Fatal(err)
			}
			result := protoMetrics(metrics)
			if tc.duration == nil && tc.memory == nil {
				if result != nil {
					t.Fatal("absent metrics became zero values")
				}
				return
			}

			if result == nil || (result.ExecutionTimeMs == nil) != (tc.duration == nil) || (result.PeakMemoryBytes == nil) != (tc.memory == nil) {
				t.Fatal("metric presence changed")
			}
			if tc.memory != nil && result.GetPeakMemoryBytes() != uint64(*tc.memory) {
				t.Fatal("wrong peak memory")
			}
		})
	}
}
