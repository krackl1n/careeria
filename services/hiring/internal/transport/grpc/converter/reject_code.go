package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func RejectCodeFromProto(value pb.RejectCode) (domain.RejectCode, error) {
	switch value {
	case pb.RejectCode_REJECT_CODE_NOT_QUALIFIED:
		return domain.RejectCodeNotQualified, nil
	case pb.RejectCode_REJECT_CODE_ASSESSMENT_FAILED:
		return domain.RejectCodeAssessmentFailed, nil
	case pb.RejectCode_REJECT_CODE_CULTURE_MISMATCH:
		return domain.RejectCodeCultureMismatch, nil
	case pb.RejectCode_REJECT_CODE_CANDIDATE_WITHDREW:
		return domain.RejectCodeCandidateWithdrew, nil
	case pb.RejectCode_REJECT_CODE_VACANCY_CLOSED:
		return domain.RejectCodeVacancyClosed, nil
	case pb.RejectCode_REJECT_CODE_OVERQUALIFIED:
		return domain.RejectCodeOverqualified, nil
	case pb.RejectCode_REJECT_CODE_OTHER:
		return domain.RejectCodeOther, nil
	default:
		return "", status.Error(codes.InvalidArgument, "invalid reject_code")
	}
}
