package validation

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ProfileMask(r *pb.UpdateProfileRequest) error {
	if r == nil || r.UpdateMask == nil || len(r.UpdateMask.Paths) == 0 || r.Details == nil {
		return status.Error(codes.InvalidArgument, "nonempty profile update mask and details are required")
	}

	seen := map[string]bool{}
	for _, p := range r.UpdateMask.Paths {
		switch p {
		case "display_name", "headline", "about", "location", "timezone", "links":
		default:
			return status.Error(codes.InvalidArgument, "unknown or nested profile update path")
		}

		if seen[p] {
			return status.Error(codes.InvalidArgument, "duplicate profile update path")
		}

		seen[p] = true
	}

	if seen["display_name"] && r.Details.DisplayName == nil {
		return status.Error(codes.InvalidArgument, "display_name cannot be cleared")
	}

	return nil
}
