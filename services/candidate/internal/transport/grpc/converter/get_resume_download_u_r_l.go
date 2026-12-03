package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	file "github.com/krackl1n/careeria/services/candidate/internal/file"
)

func ToGetResumeDownloadURLInput(actor uuid.UUID, req *pb.GetResumeDownloadURLRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, domain.ErrInvalid
	}

	id, err := UUID(req.ResumeVersionId)
	if err != nil {
		return QueryInput{}, err
	}

	return QueryInput{
		ActorID:    actor,
		ResourceID: id,
	}, nil
}

func ToGetResumeDownloadURLResponse(result file.Download) *pb.GetResumeDownloadURLResponse {
	response := &pb.GetResumeDownloadURLResponse{
		Url:       result.URL,
		ExpiresAt: stamp(result.ExpiresAt),
	}
	return response
}
