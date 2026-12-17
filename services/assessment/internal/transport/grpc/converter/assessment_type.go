package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
)

func assessmentType(value pb.AssessmentType) (assessmenttype.Type, error) {
	switch value {
	case pb.AssessmentType_ASSESSMENT_TYPE_UNSPECIFIED:
		return "", nil
	case pb.AssessmentType_ASSESSMENT_TYPE_PRACTICAL_CODE:
		return assessmenttype.PracticalCode, nil
	case pb.AssessmentType_ASSESSMENT_TYPE_LIVE_CODING:
		return assessmenttype.LiveCoding, nil
	default:
		return "", status.Error(codes.InvalidArgument, "unknown assessment type")
	}
}

func protoAssessmentType(value assessmenttype.Type) (pb.AssessmentType, error) {
	switch value {
	case "":
		return pb.AssessmentType_ASSESSMENT_TYPE_UNSPECIFIED, nil
	case assessmenttype.PracticalCode:
		return pb.AssessmentType_ASSESSMENT_TYPE_PRACTICAL_CODE, nil
	case assessmenttype.LiveCoding:
		return pb.AssessmentType_ASSESSMENT_TYPE_LIVE_CODING, nil
	default:
		return 0, status.Error(codes.Internal, "unknown assessment type")
	}
}
