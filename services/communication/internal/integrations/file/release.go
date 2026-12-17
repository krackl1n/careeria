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

func (c *Client) Release(ctx context.Context, fileID, bindingID, operationID uuid.UUID) error {
	err := retry.DoError(ctx, retry.Config[struct{}]{MaxAttempts: c.attempts, RetryIf: func(_ struct{}, err error) bool { return status.Code(err) == codes.Aborted }}, func(ctx context.Context) error {
		current, err := c.client.GetFileBinding(ctx, &pb.GetFileBindingRequest{FileId: fileID.String(), BindingId: bindingID.String()})
		if err != nil {
			return err
		}
		if current == nil || current.File == nil || current.Binding == nil || current.File.Id != fileID.String() || current.Binding.Id != bindingID.String() || current.Binding.FileId != fileID.String() || current.Binding.OwnerService != "communication" || current.Binding.ResourceType != "message" || current.File.Version < 1 || current.Binding.Version < 1 {
			return fmt.Errorf("File returned inconsistent binding state")
		}
		released, err := c.client.ReleaseBinding(ctx, &pb.ReleaseBindingRequest{FileId: fileID.String(), BindingId: bindingID.String(), OperationId: operationID.String(), ExpectedFileVersion: current.File.Version, ExpectedBindingVersion: current.Binding.Version})
		if err != nil {
			return err
		}
		if released == nil || released.Binding == nil || released.Binding.Id != bindingID.String() || released.Binding.Status != pb.FileBindingStatus_FILE_BINDING_STATUS_RELEASED || released.Binding.GetReleaseOperationId() != operationID.String() {
			return fmt.Errorf("File returned inconsistent release receipt")
		}
		return nil
	})
	return rpcclient.Error("release message binding", err)
}

func (c *Client) ReleaseReserved(ctx context.Context, sender, conversationID, messageID uuid.UUID, r reservation.Reservation) (*attachment.Attachment, error) {
	result, err := retry.Do(ctx, retry.Config[*pb.ResolveBindingReleaseResponse]{MaxAttempts: c.attempts, RetryIf: func(_ *pb.ResolveBindingReleaseResponse, err error) bool { return status.Code(err) == codes.Aborted }}, func(ctx context.Context) (*pb.ResolveBindingReleaseResponse, error) {
		return c.client.ResolveBindingRelease(ctx, &pb.ResolveBindingReleaseRequest{FileId: r.FileID.String(), BindOperationId: r.BindOperationID.String(), ReleaseOperationId: r.ReleaseOperationID.String(), ResourceType: "message", ResourceId: messageID.String()})
	})
	if status.Code(err) == codes.NotFound && r.Confirmed == nil {
		return nil, nil
	}
	if err != nil {
		return nil, rpcclient.Error("resolve message binding release", err)
	}
	if result == nil || result.File == nil || result.Binding == nil || result.File.Id != r.FileID.String() || result.Binding.FileId != r.FileID.String() || result.Binding.BindOperationId != r.BindOperationID.String() || result.Binding.GetReleaseOperationId() != r.ReleaseOperationID.String() || result.Binding.ResourceId != messageID.String() || result.Binding.ResourceType != "message" || result.Binding.OwnerService != "communication" || result.Binding.Status != pb.FileBindingStatus_FILE_BINDING_STATUS_RELEASED {
		return nil, fmt.Errorf("File returned inconsistent cancellation receipt")
	}
	if r.Confirmed != nil {
		if result.Binding.Id != r.Confirmed.BindingID.String() {
			return nil, fmt.Errorf("File cancellation binding differs")
		}
		return r.Confirmed, nil
	}
	if result.File.Verified == nil {
		return nil, nil
	}
	proof, err := bindingReceipt(result.File, result.Binding, messageID, r)
	if err != nil {
		return nil, err
	}
	return &proof.Attachment, nil
}
