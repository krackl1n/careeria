package converter

import (
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/evaluation"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
)

func protoEvaluation(value *evaluation.Result) (*pb.EvaluationResult, error) {
	if value == nil {
		return nil, nil
	}

	evaluated, err := responseTime(value.EvaluatedAt())
	if err != nil {
		return nil, err
	}

	return &pb.EvaluationResult{
		ScoreBasisPoints: uint32(value.Score()),
		IsPassed:         value.Passed(),
		AlgorithmVersion: value.AlgorithmVersion(),
		SubmissionIds:    uuidStrings(value.SubmissionIDs()),
		ReviewIds:        uuidStrings(value.ReviewIDs()),
		EvaluatedAt:      evaluated,
	}, nil
}

func protoOverview(value readmodel.Overview) (*pb.AssessmentOverview, error) {
	if value.TemplateID == uuid.Nil {
		return nil, status.Error(codes.Internal, "missing assessment overview")
	}

	kind, err := protoAssessmentType(value.AssessmentType)
	if err != nil {
		return nil, err
	}

	return &pb.AssessmentOverview{
		TemplateId:                  value.TemplateID.String(),
		Title:                       value.Title,
		AssessmentType:              kind,
		TimeLimitMinutes:            uint32(value.TimeLimit / time.Minute),
		PassingThresholdBasisPoints: uint32(value.PassingThreshold),
	}, nil
}

func protoSession(value *session.Session) (*pb.AssessmentSession, error) {
	if value == nil || value.ID == uuid.Nil || value.RevisionID == uuid.Nil ||
		value.CandidateID == uuid.Nil || value.ApplicationID == uuid.Nil {
		return nil, status.Error(codes.Internal, "missing assessment session")
	}

	state, err := protoSessionStatus(value.Status)
	if err != nil {
		return nil, err
	}

	until, err := responseTime(value.ValidUntil)
	if err != nil {
		return nil, err
	}

	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}

	updated, err := responseTime(value.UpdatedAt)
	if err != nil {
		return nil, err
	}

	started, err := optionalTime(value.StartedAt)
	if err != nil {
		return nil, err
	}

	expires, err := optionalTime(value.ExpiresAt)
	if err != nil {
		return nil, err
	}

	submitted, err := optionalTime(value.SubmittedAt)
	if err != nil {
		return nil, err
	}

	result, err := protoEvaluation(value.Result)
	if err != nil {
		return nil, err
	}

	return &pb.AssessmentSession{
		Id:            value.ID.String(),
		RevisionId:    value.RevisionID.String(),
		CandidateId:   value.CandidateID.String(),
		ApplicationId: value.ApplicationID.String(),
		Status:        state,
		ValidUntil:    until,
		StartedAt:     started,
		ExpiresAt:     expires,
		SubmittedAt:   submitted,
		Result:        result,
		Version:       value.Version,
		CreatedAt:     created,
		UpdatedAt:     updated,
	}, nil
}
