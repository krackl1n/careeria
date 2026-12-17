package runner

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/runner/admin/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/rpcclient"
)

func (c Client) Poll(ctx context.Context, operationID uuid.UUID) (submission.Observation, error) {
	if c.Runner == nil {
		return submission.Observation{}, fmt.Errorf("sandbox runner is not configured")
	}
	response, err := c.Runner.Poll(ctx, &pb.PollRequest{OperationId: operationID.String()})
	if err != nil {
		return submission.Observation{}, rpcclient.Error("poll runner operation", err)
	}
	return observation(operationID, response.GetExecution())
}
