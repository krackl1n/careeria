package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
)

func protoReport(value readmodel.Report) (*pb.AssessmentReport, error) {
	current, err := protoSession(value.Session)
	if err != nil {
		return nil, err
	}

	overview, err := protoOverview(value.Overview)
	if err != nil {
		return nil, err
	}

	policy, err := protoScoringPolicy(value.ScoringPolicy)
	if err != nil {
		return nil, err
	}

	attempts := make([]*pb.TaskSubmission, len(value.Submissions))
	for i, item := range value.Submissions {
		attempts[i], err = protoSubmission(item)
		if err != nil {
			return nil, err
		}
	}

	reviews := make([]*pb.ManualReview, len(value.Reviews))
	for i, item := range value.Reviews {
		reviews[i], err = protoReview(item)
		if err != nil {
			return nil, err
		}
	}

	return &pb.AssessmentReport{
		Session:       current,
		ScoringPolicy: policy,
		Tasks:         protoSessionTasks(value.Tasks),
		Submissions:   attempts,
		Reviews:       reviews,
		Overview:      overview,
	}, nil
}
