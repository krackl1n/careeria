package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/binding"
)

var bindingStates = map[domain.Status]pb.FileBindingStatus{
	domain.Pending:  pb.FileBindingStatus_FILE_BINDING_STATUS_PENDING,
	domain.Active:   pb.FileBindingStatus_FILE_BINDING_STATUS_ACTIVE,
	domain.Released: pb.FileBindingStatus_FILE_BINDING_STATUS_RELEASED,
}

func BindingStatus(value domain.Status) (pb.FileBindingStatus, error) {
	out, ok := bindingStates[value]
	if !ok {
		return 0, status.Error(codes.Internal, "invalid binding resource state")
	}
	return out, nil
}
