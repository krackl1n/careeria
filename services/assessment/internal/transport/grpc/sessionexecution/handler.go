package sessionexecution

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
)

type Service interface {
	AssignAssessment(
		ctx context.Context,
		actorID, revisionID, candidateID, applicationID, requestID uuid.UUID,
		reviewers []uuid.UUID,
		validUntil time.Time,
	) (*session.Session, error)
	GetMyAssignedAssessments(
		ctx context.Context,
		actorID uuid.UUID,
		statuses []session.Status,
		limit int,
		cursor *readmodel.TimeCursor,
	) (readmodel.AssignedPage, error)
	StartSession(
		ctx context.Context,
		actorID, sessionID uuid.UUID,
		expected int64,
	) (readmodel.SessionDetails, error)
	GetSessionDetails(
		ctx context.Context,
		actorID, sessionID uuid.UUID,
	) (readmodel.SessionDetails, error)
	SubmitTaskSolution(
		ctx context.Context,
		actorID, sessionID, taskID, requestID uuid.UUID,
		expected int64,
		language, sourceCode string,
	) (readmodel.SubmissionResult, int64, error)
	PollSubmissionResult(
		ctx context.Context,
		actorID, sessionID, submissionID uuid.UUID,
	) (readmodel.SubmissionResult, error)
	InitializeLiveCoding(
		ctx context.Context,
		actorID, sessionID uuid.UUID,
	) (readmodel.LiveCodingAccess, error)
	FinalizeSession(
		ctx context.Context,
		actorID, sessionID uuid.UUID,
		expected int64,
	) (*session.Session, error)
	SubmitManualReview(
		ctx context.Context,
		actorID, sessionID, requestID uuid.UUID,
		expected int64,
		scores []grading.ReviewScore,
		feedback string,
	) (*review.Review, int64, error)
	CalculateSessionScore(
		ctx context.Context,
		actorID, sessionID uuid.UUID,
		expected int64,
	) (*session.Session, error)
	GetAssessmentReport(
		ctx context.Context,
		actorID, sessionID uuid.UUID,
		limit int,
		cursor *readmodel.TimeCursor,
	) (readmodel.Report, error)
}

type Handler struct {
	pb.UnimplementedSessionExecutionServiceServer
	service         Service
	defaultPageSize int
}

func NewHandler(service Service, defaultPageSize int) (*Handler, error) {
	if service == nil {
		return nil, fmt.Errorf("session execution service is required")
	}

	if defaultPageSize < 1 || defaultPageSize > 100 {
		return nil, fmt.Errorf("session execution default page size must be within 1..100")
	}

	return &Handler{service: service, defaultPageSize: defaultPageSize}, nil
}
