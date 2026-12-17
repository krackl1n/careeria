package runner

import (
	"fmt"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/runner/admin/v1"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
)

var statuses = map[pb.ExecutionStatus]submission.Status{
	pb.ExecutionStatus_EXECUTION_STATUS_PENDING:           submission.Pending,
	pb.ExecutionStatus_EXECUTION_STATUS_RUNNING:           submission.Running,
	pb.ExecutionStatus_EXECUTION_STATUS_PASSED:            submission.Passed,
	pb.ExecutionStatus_EXECUTION_STATUS_FAILED:            submission.Failed,
	pb.ExecutionStatus_EXECUTION_STATUS_COMPILATION_ERROR: submission.CompilationError,
	pb.ExecutionStatus_EXECUTION_STATUS_TIMEOUT:           submission.Timeout,
}

func observation(operationID uuid.UUID, value *pb.Execution) (submission.Observation, error) {
	if operationID == uuid.Nil || value.GetOperationId() != operationID.String() {
		return submission.Observation{}, fmt.Errorf("runner response: %w", domain.ErrOperationMismatch)
	}
	status, ok := statuses[value.Status]
	if !ok {
		return submission.Observation{}, fmt.Errorf("unknown runner execution status")
	}
	metrics, err := submission.NewMetrics(value.ExecutionTimeMs, value.PeakMemoryBytes)
	if err != nil {
		return submission.Observation{}, fmt.Errorf("runner execution metrics: %w", err)
	}
	return submission.Observation{OperationID: operationID, Status: status, Metrics: metrics}, nil
}
