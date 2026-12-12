package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/file"
)

var fileStates = map[domain.State]pb.FileState{
	domain.Uploading: pb.FileState_FILE_STATE_UPLOADING,
	domain.Checking:  pb.FileState_FILE_STATE_CHECKING,
	domain.Ready:     pb.FileState_FILE_STATE_READY,
	domain.Rejected:  pb.FileState_FILE_STATE_REJECTED,
	domain.Deleting:  pb.FileState_FILE_STATE_DELETING,
	domain.Deleted:   pb.FileState_FILE_STATE_DELETED,
}

func FileState(value domain.State) (pb.FileState, error) {
	out, ok := fileStates[value]
	if !ok {
		return 0, status.Error(codes.Internal, "invalid file resource state")
	}
	return out, nil
}
