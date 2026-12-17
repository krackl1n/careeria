package runner

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/runner/admin/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/rpcclient"
)

type TestSuites interface {
	Download(context.Context, uuid.UUID, uuid.UUID) (string, string, time.Time, error)
}

type Client struct {
	Runner pb.SandboxRunnerServiceClient
	Files  TestSuites
}

func (c Client) Supported(ctx context.Context) ([]string, error) {
	if c.Runner == nil {
		return nil, fmt.Errorf("sandbox runner is not configured")
	}
	response, err := c.Runner.ListLanguages(ctx, &pb.ListLanguagesRequest{})
	if err != nil {
		return nil, rpcclient.Error("list runner languages", err)
	}
	if response == nil || response.Validate() != nil {
		return nil, fmt.Errorf("Runner returned an invalid language catalog")
	}
	return response.Languages, nil
}
