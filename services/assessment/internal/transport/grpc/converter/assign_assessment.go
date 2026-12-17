package converter

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
)

type AssignAssessmentInput struct {
	RevisionID    uuid.UUID
	CandidateID   uuid.UUID
	ApplicationID uuid.UUID
	RequestID     uuid.UUID
	Reviewers     []uuid.UUID
	ValidUntil    time.Time
}

func ToAssignAssessmentInput(req *pb.AssignAssessmentRequest) (AssignAssessmentInput, error) {
	var out AssignAssessmentInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.RevisionID, err = requestUUID(req.GetRevisionId(), "revision_id")
	if err != nil {
		return out, err
	}

	out.CandidateID, err = requestUUID(req.GetCandidateId(), "candidate_id")
	if err != nil {
		return out, err
	}

	out.ApplicationID, err = requestUUID(req.GetApplicationId(), "application_id")
	if err != nil {
		return out, err
	}

	out.RequestID, err = requestUUID(req.GetCreateRequestId(), "create_request_id")
	if err != nil {
		return out, err
	}

	out.Reviewers = make([]uuid.UUID, len(req.GetReviewerIdentityIds()))
	for i, id := range req.GetReviewerIdentityIds() {
		out.Reviewers[i], err = requestUUID(id, fmt.Sprintf("reviewer_identity_ids[%d]", i))
		if err != nil {
			return out, err
		}
	}

	if req.GetValidUntil().CheckValid() != nil {
		return out, status.Error(codes.InvalidArgument, "invalid valid_until")
	}

	out.ValidUntil = req.GetValidUntil().AsTime()

	return out, nil
}

func FromAssignAssessmentOutput(value *session.Session) (*pb.AssignAssessmentResponse, error) {
	resultSession, err := protoSession(value)
	if err != nil {
		return nil, err
	}

	return &pb.AssignAssessmentResponse{
		Session: resultSession,
	}, nil
}
