package runner

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/runner/admin/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/rpcclient"
)

func (c Client) Submit(ctx context.Context, attempt *submission.Submission, fileID uuid.UUID) (submission.Observation, error) {
	if c.Runner == nil || attempt == nil {
		return submission.Observation{}, fmt.Errorf("runner and submission are required")
	}
	req := &pb.SubmitRequest{
		OperationId:  attempt.RunnerOperationID.String(),
		SubmissionId: attempt.ID.String(),
		TaskId:       attempt.TaskID.String(),
		Language:     attempt.Language,
		SourceCode:   attempt.SourceCode,
	}
	if fileID != uuid.Nil {
		if c.Files == nil {
			return submission.Observation{}, fmt.Errorf("test suite client is required")
		}
		link, digest, expires, err := c.Files.Download(ctx, attempt.RevisionID, fileID)
		if err != nil {
			return submission.Observation{}, fmt.Errorf("prepare runner test suite: %w", err)
		}
		req.TestSuite = &pb.TestSuite{FileId: fileID.String(), Sha256: digest, DownloadUrl: link, ExpiresAt: timestamppb.New(expires)}
	}
	response, err := c.Runner.Submit(ctx, req)
	if err != nil {
		return submission.Observation{}, rpcclient.Error("submit runner operation", err)
	}
	return observation(attempt.RunnerOperationID, response.GetExecution())
}
