package converter

import (
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func profilePatch(req *pb.UpdateProfileRequest) ([]profile.PresentationField, profile.Presentation) {
	fields := make([]profile.PresentationField, len(req.UpdateMask.Paths))
	for i, path := range req.UpdateMask.Paths {
		fields[i] = profile.PresentationField(path)
	}
	d := req.Details
	return fields, profile.Presentation{
		DisplayName: d.GetDisplayName(),
		Headline:    d.GetHeadline(),
		About:       d.GetAbout(),
		Location:    d.GetLocation(),
		Timezone:    d.GetTimezone(),
		Links:       linksInput(d.GetLinks()),
	}
}

func searchStatus(v pb.JobSearchStatus) (profile.SearchStatus, error) {
	s, err := enumName(int32(v), pb.JobSearchStatus_name, "JOB_SEARCH_STATUS_", false)
	return profile.SearchStatus(s), apperr.Wrap("converter.searchStatus", err)
}

func visibility(v pb.ProfileVisibility) (profile.Visibility, error) {
	s, err := enumName(int32(v), pb.ProfileVisibility_name, "PROFILE_VISIBILITY_", false)
	return profile.Visibility(s), apperr.Wrap("converter.visibility", err)
}

func contactVisibility(v pb.ContactVisibility) (profile.ContactVisibility, error) {
	s, err := enumName(int32(v), pb.ContactVisibility_name, "CONTACT_VISIBILITY_", false)
	return profile.ContactVisibility(s), apperr.Wrap("converter.contactVisibility", err)
}
