package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/validation"
)

func profilePatch(req *pb.UpdateProfileRequest) (command.ProfilePatch, error) {
	if err := validation.ProfileMask(req); err != nil {
		return command.ProfilePatch{}, err
	}
	var p command.ProfilePatch
	d := req.Details
	for _, path := range req.UpdateMask.Paths {
		switch path {
		case "display_name":
			p.DisplayName = command.Field[string]{Set: true, Value: d.GetDisplayName()}
		case "headline":
			p.Headline = command.Field[string]{Set: true, Value: d.GetHeadline()}
		case "about":
			p.About = command.Field[string]{Set: true, Value: d.GetAbout()}
		case "location":
			p.Location = command.Field[string]{Set: true, Value: d.GetLocation()}
		case "timezone":
			p.Timezone = command.Field[string]{Set: true, Value: d.GetTimezone()}
		case "links":
			p.Links = command.Field[[]profile.Link]{Set: true, Value: linksInput(d.Links)}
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
