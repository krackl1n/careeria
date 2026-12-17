package converter

import (
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
)

func configuration(value *pb.DraftRevisionInput) (revision.Configuration, error) {
	if value == nil {
		return revision.Configuration{}, nil
	}

	kind, err := assessmentType(value.GetAssessmentType())
	if err != nil {
		return revision.Configuration{}, err
	}

	policy, err := scoringPolicy(value.GetScoringPolicy())
	if err != nil {
		return revision.Configuration{}, err
	}

	return revision.Configuration{
		AssessmentType:      kind,
		ScoringPolicy:       policy,
		TimeLimit:           time.Duration(value.GetTimeLimitMinutes()) * time.Minute,
		PassingThreshold:    score.Percentage(value.GetPassingThresholdBasisPoints()),
		HasPassingThreshold: value.PassingThresholdBasisPoints != nil,
	}, nil
}

func protoRevisionStatus(value revision.Status) (pb.RevisionStatus, error) {
	switch value {
	case revision.Draft:
		return pb.RevisionStatus_REVISION_STATUS_DRAFT, nil
	case revision.Published:
		return pb.RevisionStatus_REVISION_STATUS_PUBLISHED, nil
	default:
		return 0, status.Error(codes.Internal, "unknown revision status")
	}
}

func protoRevisionSummary(value readmodel.RevisionSummary) (*pb.RevisionSummary, error) {
	if value.ID == uuid.Nil || value.TemplateID == uuid.Nil {
		return nil, status.Error(codes.Internal, "missing revision identifiers")
	}

	kind, err := protoAssessmentType(value.AssessmentType)
	if err != nil {
		return nil, err
	}

	state, err := protoRevisionStatus(value.Status)
	if err != nil {
		return nil, err
	}

	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &pb.RevisionSummary{
		Id:             value.ID.String(),
		TemplateId:     value.TemplateID.String(),
		Ordinal:        value.Ordinal,
		AssessmentType: kind,
		Status:         state,
		Version:        value.Version,
		CreatedAt:      created,
	}, nil
}

func protoRevision(value *revision.Revision) (*pb.TemplateRevision, error) {
	if value == nil || value.ID == uuid.Nil || value.TemplateID == uuid.Nil {
		return nil, status.Error(codes.Internal, "missing template revision")
	}

	kind, err := protoAssessmentType(value.Configuration.AssessmentType)
	if err != nil {
		return nil, err
	}

	state, err := protoRevisionStatus(value.Status)
	if err != nil {
		return nil, err
	}

	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}

	policy, err := protoScoringPolicy(value.Configuration.ScoringPolicy)
	if err != nil {
		return nil, err
	}

	result := &pb.TemplateRevision{
		Id:             value.ID.String(),
		TemplateId:     value.TemplateID.String(),
		Ordinal:        value.Ordinal,
		AssessmentType: kind,
		ScoringPolicy:  policy,
		Status:         state,
		Version:        value.Version,
		Tasks:          protoAssessmentTasks(value.Tasks),
		CreatedAt:      created,
	}

	if value.Configuration.TimeLimit != 0 {
		minutes := uint32(value.Configuration.TimeLimit / time.Minute)
		result.TimeLimitMinutes = &minutes
	}

	if value.Configuration.HasPassingThreshold {
		threshold := uint32(value.Configuration.PassingThreshold)
		result.PassingThresholdBasisPoints = &threshold
	}

	return result, nil
}
