package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
)

func protoSubmissionStatus(value submission.Status) (pb.SubmissionStatus, error) {
	switch value {
	case submission.Pending:
		return pb.SubmissionStatus_SUBMISSION_STATUS_PENDING, nil
	case submission.Running:
		return pb.SubmissionStatus_SUBMISSION_STATUS_RUNNING, nil
	case submission.Passed:
		return pb.SubmissionStatus_SUBMISSION_STATUS_PASSED, nil
	case submission.Failed:
		return pb.SubmissionStatus_SUBMISSION_STATUS_FAILED, nil
	case submission.CompilationError:
		return pb.SubmissionStatus_SUBMISSION_STATUS_COMPILATION_ERROR, nil
	case submission.Timeout:
		return pb.SubmissionStatus_SUBMISSION_STATUS_TIMEOUT, nil
	default:
		return 0, status.Error(codes.Internal, "unknown submission status")
	}
}

func protoMetrics(value submission.Metrics) *pb.ExecutionMetrics {
	duration, hasDuration := value.ExecutionTimeMS()
	memory, hasMemory := value.PeakMemoryBytes()
	if !hasDuration && !hasMemory {
		return nil
	}

	result := &pb.ExecutionMetrics{}
	if hasDuration {
		ms := uint64(duration)
		result.ExecutionTimeMs = &ms
	}

	if hasMemory {
		size := uint64(memory)
		result.PeakMemoryBytes = &size
	}

	return result
}

func protoSubmission(value readmodel.SubmissionResult) (*pb.TaskSubmission, error) {
	if value.ID == uuid.Nil || value.SessionID == uuid.Nil || value.TaskID == uuid.Nil {
		return nil, status.Error(codes.Internal, "missing task submission")
	}

	state, err := protoSubmissionStatus(value.Status)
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

	return &pb.TaskSubmission{
		Id:        value.ID.String(),
		SessionId: value.SessionID.String(),
		TaskId:    value.TaskID.String(),
		Language:  value.Language,
		Status:    state,
		Metrics:   protoMetrics(value.Metrics),
		Version:   value.Version,
		CreatedAt: created,
		UpdatedAt: updated,
	}, nil
}
