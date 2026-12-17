package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
)

func MessageSendStatusToProto(value sendoperation.Status) (pb.MessageSendStatus, error) {
	switch value {
	case sendoperation.Preparing:
		return pb.MessageSendStatus_MESSAGE_SEND_STATUS_PREPARING, nil
	case sendoperation.Ready:
		return pb.MessageSendStatus_MESSAGE_SEND_STATUS_READY, nil
	case sendoperation.Sent:
		return pb.MessageSendStatus_MESSAGE_SEND_STATUS_SENT, nil
	case sendoperation.Failed:
		return pb.MessageSendStatus_MESSAGE_SEND_STATUS_FAILED, nil
	default:
		return 0, status.Error(codes.Internal, "unknown domain send status")
	}
}
