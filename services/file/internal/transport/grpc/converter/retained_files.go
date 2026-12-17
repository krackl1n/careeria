package converter

import (
	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/admin/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
)

func RetentionIDs(req *pb.ResolveRetainedFilesRequest) (uuid.UUID, []uuid.UUID, error) {
	id, err := requestUUID(req.GetResourceId(), "resource_id")
	if err != nil {
		return uuid.Nil, nil, err
	}
	ids := make([]uuid.UUID, len(req.FileIds))
	for i, value := range req.FileIds {
		ids[i], err = requestUUID(value, "file_ids")
		if err != nil {
			return uuid.Nil, nil, err
		}
	}
	return id, ids, nil
}

func RetainedFiles(files []readmodel.RetainedFile) *pb.ResolveRetainedFilesResponse {
	result := &pb.ResolveRetainedFilesResponse{Files: make([]*pb.RetainedFile, len(files))}
	for i, file := range files {
		result.Files[i] = &pb.RetainedFile{FileId: file.FileID.String(), BindingId: file.BindingID.String(), Sha256: file.SHA256}
	}
	return result
}
