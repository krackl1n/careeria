package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func InterviewTypeFromProto(value pb.InterviewType) (domain.InterviewType, error) {
	switch value {
	case pb.InterviewType_INTERVIEW_TYPE_SCREENING:
		return domain.TypeScreening, nil
	case pb.InterviewType_INTERVIEW_TYPE_TECHNICAL:
		return domain.TypeTechnical, nil
	case pb.InterviewType_INTERVIEW_TYPE_SYSTEM_DESIGN:
		return domain.TypeSystemDesign, nil
	case pb.InterviewType_INTERVIEW_TYPE_BEHAVIORAL:
		return domain.TypeBehavioral, nil
	case pb.InterviewType_INTERVIEW_TYPE_BAR_RAISER:
		return domain.TypeBarRaiser, nil
	case pb.InterviewType_INTERVIEW_TYPE_EXECUTIVE:
		return domain.TypeExecutive, nil
	default:
		return "", status.Error(codes.InvalidArgument, "invalid interview_type")
	}
}

func InterviewTypeToProto(value domain.InterviewType) (pb.InterviewType, error) {
	switch value {
	case domain.TypeScreening:
		return pb.InterviewType_INTERVIEW_TYPE_SCREENING, nil
	case domain.TypeTechnical:
		return pb.InterviewType_INTERVIEW_TYPE_TECHNICAL, nil
	case domain.TypeSystemDesign:
		return pb.InterviewType_INTERVIEW_TYPE_SYSTEM_DESIGN, nil
	case domain.TypeBehavioral:
		return pb.InterviewType_INTERVIEW_TYPE_BEHAVIORAL, nil
	case domain.TypeBarRaiser:
		return pb.InterviewType_INTERVIEW_TYPE_BAR_RAISER, nil
	case domain.TypeExecutive:
		return pb.InterviewType_INTERVIEW_TYPE_EXECUTIVE, nil
	default:
		return 0, status.Error(codes.Internal, "invalid hiring resource interview_type")
	}
}
