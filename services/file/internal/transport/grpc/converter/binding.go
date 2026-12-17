package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/binding"
)

func Binding(value *domain.Binding) (*pb.FileResourceBinding, error) {
	if value == nil {
		return nil, status.Error(codes.Internal, "missing file binding")
	}
	state, err := BindingStatus(value.Status)
	if err != nil {
		return nil, err
	}
	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}
	released, err := optionalTime(value.ReleasedAt)
	if err != nil {
		return nil, err
	}
	var releaseOperation *string
	if value.ReleaseOperationID != uuid.Nil {
		id := value.ReleaseOperationID.String()
		releaseOperation = &id
	}
	return &pb.FileResourceBinding{
		Id:                 value.ID.String(),
		FileId:             value.FileID.String(),
		OwnerService:       value.OwnerService,
		ResourceType:       value.ResourceType,
		ResourceId:         value.ResourceID.String(),
		BindOperationId:    value.BindOperationID.String(),
		ReleaseOperationId: releaseOperation,
		Status:             state,
		Version:            value.Version,
		CreatedAt:          created,
		ReleasedAt:         released,
	}, nil
}
