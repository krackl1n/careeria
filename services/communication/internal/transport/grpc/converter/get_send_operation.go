package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
)

type GetSendOperationInput struct {
	ConversationID uuid.UUID
	OperationID    uuid.UUID
}

func ToGetSendOperationInput(req *pb.GetSendOperationRequest) (GetSendOperationInput, error) {
	var out GetSendOperationInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.ConversationID, err = requestUUID(req.GetConversationId(), "conversation_id")
	if err != nil {
		return out, err
	}

	out.OperationID, err = requestUUID(req.GetOperationId(), "operation_id")
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromGetSendOperationOutput(operation *sendoperation.Operation, value readmodel.Message) (*pb.GetSendOperationResponse, error) {
	op, err := SendOperation(operation)
	if err != nil {
		return nil, err
	}

	item, err := sendResultMessage(operation, value)
	if err != nil {
		return nil, err
	}

	return &pb.GetSendOperationResponse{Operation: op, Message: item}, nil
}
