package file

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/rpcclient"
	"time"
)

func (c *Client) Download(ctx context.Context, actor, conversationID, messageID uuid.UUID, a attachment.Attachment) (attachment.Download, error) {
	if a.MessageID != messageID {
		return attachment.Download{}, fmt.Errorf("message attachment scope differs")
	}
	state, err := c.client.GetFileBinding(ctx, &pb.GetFileBindingRequest{FileId: a.FileID.String(), BindingId: a.BindingID.String()})
	if err != nil {
		return attachment.Download{}, rpcclient.Error("inspect download binding", err)
	}
	if state == nil || state.Binding == nil || state.Binding.Id != a.BindingID.String() || state.Binding.FileId != a.FileID.String() || state.Binding.ResourceId != messageID.String() || state.Binding.ResourceType != "message" || state.Binding.OwnerService != "communication" {
		return attachment.Download{}, fmt.Errorf("File returned inconsistent download binding")
	}
	result, err := c.client.GetDownloadURL(ctx, &pb.GetDownloadURLRequest{FileId: a.FileID.String(), BindingId: a.BindingID.String()})
	if err != nil {
		return attachment.Download{}, rpcclient.Error("get message attachment URL", err)
	}
	if result == nil || result.ExpiresAt == nil || result.ExpiresAt.CheckValid() != nil {
		return attachment.Download{}, fmt.Errorf("File returned invalid download expiry")
	}
	value := attachment.Download{URL: result.Url, ExpiresAt: result.ExpiresAt.AsTime()}
	if err := value.Validate(time.Now().UTC()); err != nil {
		return attachment.Download{}, fmt.Errorf("File download grant: %w", err)
	}
	return value, nil
}
