package runner

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/runner/admin/v1"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
)

func TestObservation(t *testing.T) {
	id := uuid.New()
	for _, tc := range []struct {
		name  string
		value *pb.Execution
		want  submission.Status
		cause error
	}{
		{name: "pending", value: &pb.Execution{OperationId: id.String(), Status: pb.ExecutionStatus_EXECUTION_STATUS_PENDING}, want: submission.Pending},
		{name: "compilation error", value: &pb.Execution{OperationId: id.String(), Status: pb.ExecutionStatus_EXECUTION_STATUS_COMPILATION_ERROR}, want: submission.CompilationError},
		{name: "timeout", value: &pb.Execution{OperationId: id.String(), Status: pb.ExecutionStatus_EXECUTION_STATUS_TIMEOUT}, want: submission.Timeout},
		{name: "wrong operation", value: &pb.Execution{OperationId: uuid.NewString(), Status: pb.ExecutionStatus_EXECUTION_STATUS_PASSED}, cause: domain.ErrOperationMismatch},
		{name: "missing execution", cause: domain.ErrOperationMismatch},
		{name: "negative memory", value: &pb.Execution{OperationId: id.String(), Status: pb.ExecutionStatus_EXECUTION_STATUS_FAILED, PeakMemoryBytes: proto.Int64(-1)}, cause: domain.ErrInvalid},
		{name: "invalid status", value: &pb.Execution{OperationId: id.String(), Status: pb.ExecutionStatus(555)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := observation(id, tc.value)
			if tc.want == "" {
				if err == nil || (tc.cause != nil && !errors.Is(err, tc.cause)) {
					t.Fatalf("error: %v", err)
				}
				return
			}
			if err != nil || result.Status != tc.want || result.OperationID != id {
				t.Fatalf("result: %v, error: %v", result, err)
			}
		})
	}
}
