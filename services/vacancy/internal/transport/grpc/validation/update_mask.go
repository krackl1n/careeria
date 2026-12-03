package validation

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func UpdateMask(request *pb.UpdateVacancyDetailsRequest) error {
	if request == nil || request.UpdateMask == nil || len(request.UpdateMask.Paths) == 0 {
		return status.Error(codes.InvalidArgument, "update mask is required")
	}

	seen := make(map[string]bool, len(request.UpdateMask.Paths))
	for _, path := range request.UpdateMask.Paths {
		if seen[path] {
			return status.Error(codes.InvalidArgument, "duplicate update mask path")
		}

		seen[path] = true
		switch path {
		case "title":
			if request.Title == nil {
				return status.Error(codes.InvalidArgument, "title is required")
			}
		case "description":
			if request.Description == nil {
				return status.Error(codes.InvalidArgument, "description is required")
			}
		case "work_format":
			if request.WorkFormat == nil {
				return status.Error(codes.InvalidArgument, "work format is required")
			}
		case "location", "required_experience", "employment_type", "compensation", "skills":
		default:
			return status.Error(codes.InvalidArgument, "unknown update mask path")
		}
	}

	return nil
}
