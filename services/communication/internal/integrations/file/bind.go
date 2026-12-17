package file

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/retry"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reservation"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/rpcclient"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (c *Client) Bind(ctx context.Context, sender, conversationID, messageID uuid.UUID, r reservation.Reservation) (attachment.Binding, error) {
	value, err := retry.Do(ctx, retry.Config[attachment.Binding]{MaxAttempts: c.attempts, RetryIf: func(_ attachment.Binding, err error) bool { return status.Code(err) == codes.Aborted }}, func(ctx context.Context) (attachment.Binding, error) {
		inspection, err := c.client.InspectFileForBinding(ctx, &pb.InspectFileForBindingRequest{FileId: r.FileID.String(), ResourceType: "message", ResourceId: messageID.String()})
		if err != nil {
			return attachment.Binding{}, err
		}
		if inspection == nil || inspection.File == nil || inspection.File.Id != r.FileID.String() || inspection.File.Version < 1 {
			return attachment.Binding{}, fmt.Errorf("File returned invalid inspection")
		}
		bound, err := c.client.BindFile(ctx, &pb.BindFileRequest{FileId: r.FileID.String(), OperationId: r.BindOperationID.String(), ExpectedFileVersion: inspection.File.Version, ResourceType: "message", ResourceId: messageID.String()})
		if err != nil {
			return attachment.Binding{}, err
		}
		if bound == nil {
			return attachment.Binding{}, fmt.Errorf("File returned no bind result")
		}
		return bindingReceipt(inspection.File, bound.Binding, messageID, r)
	})
	if err != nil {
		return attachment.Binding{}, rpcclient.Error("bind message file", err)
	}
	return value, nil
}
