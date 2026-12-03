package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
)

func ToListResumeVersionsInput(actor uuid.UUID, req *pb.ListResumeVersionsRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, domain.ErrInvalid
	}
	id, err := UUID(req.ResumeId)
	if err != nil {
		return QueryInput{}, err
	}
	return pageInput(actor, id, "versions", req.PageSize, req.PageToken)
}
func ToListResumeVersionsResponse(result view.VersionPage, input QueryInput) (*pb.ListResumeVersionsResponse, error) {
	token, err := encodePageToken(nil, result.NextOrdinal, input.Scope)
	if err != nil {
		return nil, err
	}
	response := &pb.ListResumeVersionsResponse{NextPageToken: token}
	for _, item := range result.Versions {
		response.ResumeVersions = append(response.ResumeVersions, VersionState(item))
	}
	return response, nil
}
