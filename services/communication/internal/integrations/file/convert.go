package file

import (
	"fmt"
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reservation"
)

func bindingReceipt(f *pb.StoredFile, b *pb.FileResourceBinding, messageID uuid.UUID, r reservation.Reservation) (attachment.Binding, error) {
	if f == nil || f.Verified == nil || b == nil || b.CreatedAt == nil || b.CreatedAt.CheckValid() != nil || f.Id != r.FileID.String() || b.FileId != f.Id || b.OwnerService != "communication" || b.ResourceType != "message" || b.ResourceId != messageID.String() || b.BindOperationId != r.BindOperationID.String() {
		return attachment.Binding{}, fmt.Errorf("File returned inconsistent binding receipt")
	}
	bindingID, err := uuid.Parse(b.Id)
	if err != nil {
		return attachment.Binding{}, fmt.Errorf("binding receipt ID: %w", err)
	}
	ownerID, err := uuid.Parse(f.OwnerIdentityId)
	if err != nil || ownerID == uuid.Nil {
		return attachment.Binding{}, fmt.Errorf("File returned invalid owner identity")
	}
	value, err := attachment.New(r.AttachmentID, messageID, r.FileID, bindingID, r.BindOperationID, r.ReleaseOperationID, f.DeclaredFilename, f.Verified.MimeType, f.Verified.SizeBytes, b.CreatedAt.AsTime())
	if err != nil {
		return attachment.Binding{}, fmt.Errorf("convert File binding receipt: %w", err)
	}
	return attachment.Binding{Attachment: value, OwnerIdentityID: ownerID, Purpose: f.Purpose, Ready: f.State == pb.FileState_FILE_STATE_READY && b.Status == pb.FileBindingStatus_FILE_BINDING_STATUS_ACTIVE}, nil
}
