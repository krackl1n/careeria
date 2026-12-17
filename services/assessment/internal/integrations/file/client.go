package file

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	adminpb "github.com/krackl1n/careeria/contracts/gen/careeria/file/admin/v1"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/rpcclient"
)

type Client struct {
	Retention adminpb.FileRetentionServiceClient
	Bindings  pb.FileBindingServiceClient
}

func (c Client) resolve(ctx context.Context, revisionID uuid.UUID, ids []uuid.UUID) ([]*adminpb.RetainedFile, error) {
	if c.Retention == nil {
		return nil, fmt.Errorf("file retention is not configured")
	}
	req := &adminpb.ResolveRetainedFilesRequest{
		ResourceType: "assessment_revision",
		ResourceId:   revisionID.String(),
		Purpose:      "assessment_test_suite",
		FileIds:      make([]string, len(ids)),
	}
	expected := make(map[string]bool, len(ids))
	for i, id := range ids {
		req.FileIds[i] = id.String()
		expected[id.String()] = true
	}
	response, err := c.Retention.ResolveRetainedFiles(ctx, req)
	if err != nil {
		return nil, rpcclient.Error("resolve test suite retention", err)
	}
	if response == nil || response.Validate() != nil || len(response.Files) != len(ids) {
		return nil, fmt.Errorf("File returned incomplete test suite bindings")
	}
	for _, item := range response.Files {
		if !expected[item.GetFileId()] || item.GetBindingId() == uuid.Nil.String() {
			return nil, fmt.Errorf("File returned an unexpected test suite binding")
		}
		delete(expected, item.FileId)
	}
	return response.Files, nil
}

func (c Client) RequireRetained(ctx context.Context, companyID, revisionID uuid.UUID, ids []uuid.UUID) error {
	if companyID == uuid.Nil || revisionID == uuid.Nil {
		return fmt.Errorf("test suite company and revision are required")
	}
	_, err := c.resolve(ctx, revisionID, ids)
	return err
}
