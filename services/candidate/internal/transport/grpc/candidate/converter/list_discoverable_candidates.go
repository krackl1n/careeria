package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
)

func ToListDiscoverableCandidatesInput(actor uuid.UUID, req *pb.ListDiscoverableCandidatesRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, domain.ErrInvalid
	}
	id := uuid.Nil
	return pageInput(actor, id, "candidates", req.PageSize, req.PageToken)
}
func ToListDiscoverableCandidatesResponse(result view.Page, input QueryInput) (*pb.ListDiscoverableCandidatesResponse, error) {
	token, err := encodePageToken(result.Next, nil, input.Scope)
	if err != nil {
		return nil, err
	}
	response := &pb.ListDiscoverableCandidatesResponse{NextPageToken: token}
	for _, item := range result.Candidates {
		response.Candidates = append(response.Candidates, Card(item))
	}
	return response, nil
}
