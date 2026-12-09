package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func PipelineStageFromProto(value pb.PipelineStage) (domain.PipelineStage, error) {
	switch value {
	case pb.PipelineStage_PIPELINE_STAGE_APPLIED:
		return domain.StageApplied, nil
	case pb.PipelineStage_PIPELINE_STAGE_SCREENING:
		return domain.StageScreening, nil
	case pb.PipelineStage_PIPELINE_STAGE_TECH_ASSESSMENT:
		return domain.StageTechAssessment, nil
	case pb.PipelineStage_PIPELINE_STAGE_INTERVIEW:
		return domain.StageInterview, nil
	case pb.PipelineStage_PIPELINE_STAGE_OFFER_PENDING:
		return domain.StageOfferPending, nil
	case pb.PipelineStage_PIPELINE_STAGE_OFFER_ACCEPTED:
		return domain.StageOfferAccepted, nil
	case pb.PipelineStage_PIPELINE_STAGE_HIRED:
		return domain.StageHired, nil
	case pb.PipelineStage_PIPELINE_STAGE_REJECTED:
		return domain.StageRejected, nil
	case pb.PipelineStage_PIPELINE_STAGE_WITHDRAWN:
		return domain.StageWithdrawn, nil
	default:
		return "", status.Error(codes.InvalidArgument, "invalid pipeline_stage")
	}
}

func PipelineStageToProto(value domain.PipelineStage) (pb.PipelineStage, error) {
	switch value {
	case domain.StageApplied:
		return pb.PipelineStage_PIPELINE_STAGE_APPLIED, nil
	case domain.StageScreening:
		return pb.PipelineStage_PIPELINE_STAGE_SCREENING, nil
	case domain.StageTechAssessment:
		return pb.PipelineStage_PIPELINE_STAGE_TECH_ASSESSMENT, nil
	case domain.StageInterview:
		return pb.PipelineStage_PIPELINE_STAGE_INTERVIEW, nil
	case domain.StageOfferPending:
		return pb.PipelineStage_PIPELINE_STAGE_OFFER_PENDING, nil
	case domain.StageOfferAccepted:
		return pb.PipelineStage_PIPELINE_STAGE_OFFER_ACCEPTED, nil
	case domain.StageHired:
		return pb.PipelineStage_PIPELINE_STAGE_HIRED, nil
	case domain.StageRejected:
		return pb.PipelineStage_PIPELINE_STAGE_REJECTED, nil
	case domain.StageWithdrawn:
		return pb.PipelineStage_PIPELINE_STAGE_WITHDRAWN, nil
	default:
		return 0, status.Error(codes.Internal, "invalid hiring resource pipeline_stage")
	}
}
