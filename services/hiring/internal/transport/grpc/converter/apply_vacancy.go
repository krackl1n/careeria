package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ApplyVacancyInput struct {
	VacancyID   uuid.UUID
	CandidateID uuid.UUID
}

func ToApplyVacancyInput(req *pb.ApplyVacancyRequest) (ApplyVacancyInput, error) {
	var out ApplyVacancyInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.VacancyID, err = UUID(req.VacancyId, "vacancy_id")
	if err != nil {
		return out, err
	}
	out.CandidateID, err = UUID(req.CandidateId, "candidate_id")
	if err != nil {
		return out, err
	}
	return out, nil
}

func ToApplyVacancyResponse(value uuid.UUID) (*pb.ApplyVacancyResponse, error) {
	if value == uuid.Nil {
		return nil, status.Error(codes.Internal, "missing created resource ID")
	}
	return &pb.ApplyVacancyResponse{ApplicationId: value.String()}, nil
}
