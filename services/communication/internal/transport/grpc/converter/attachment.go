package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
)

func Attachment(value attachment.Attachment) (*pb.MessageAttachment, error) {
	if value.ID == uuid.Nil || value.FileID == uuid.Nil {
		return nil, status.Error(codes.Internal, "invalid message attachment")
	}

	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &pb.MessageAttachment{
		Id:        value.ID.String(),
		FileId:    value.FileID.String(),
		FileName:  value.FileName,
		SizeBytes: value.SizeBytes,
		MimeType:  value.MIMEType,
		CreatedAt: created,
	}, nil
}
