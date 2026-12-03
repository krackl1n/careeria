package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/validation"
)

func profilePatch(req *pb.UpdateProfileRequest) (dto.ProfilePatch, error) {
	if err := validation.ProfileMask(req); err != nil {
		return dto.ProfilePatch{}, err
	}

	var p dto.ProfilePatch
	d := req.Details
	for _, path := range req.UpdateMask.Paths {
		switch path {
		case "display_name":
			p.DisplayName = dto.Field[string]{
				Set:   true,
				Value: d.GetDisplayName(),
			}
		case "headline":
			p.Headline = dto.Field[string]{
				Set:   true,
				Value: d.GetHeadline(),
			}
		case "about":
			p.About = dto.Field[string]{
				Set:   true,
				Value: d.GetAbout(),
			}
		case "location":
			p.Location = dto.Field[string]{
				Set:   true,
				Value: d.GetLocation(),
			}
		case "timezone":
			p.Timezone = dto.Field[string]{
				Set:   true,
				Value: d.GetTimezone(),
			}
		case "links":
			p.Links = dto.Field[[]profile.Link]{
				Set:   true,
				Value: linksInput(d.Links),
			}
		}
	}

	return p, nil
}

func searchStatus(v pb.JobSearchStatus) (profile.SearchStatus, error) {
	s, err := enumName(int32(v), pb.JobSearchStatus_name, "JOB_SEARCH_STATUS_", false)
	return profile.SearchStatus(s), err
}

func visibility(v pb.ProfileVisibility) (profile.Visibility, error) {
	s, err := enumName(int32(v), pb.ProfileVisibility_name, "PROFILE_VISIBILITY_", false)
	return profile.Visibility(s), err
}

func contactVisibility(v pb.ContactVisibility) (profile.ContactVisibility, error) {
	s, err := enumName(int32(v), pb.ContactVisibility_name, "CONTACT_VISIBILITY_", false)
	return profile.ContactVisibility(s), err
}
