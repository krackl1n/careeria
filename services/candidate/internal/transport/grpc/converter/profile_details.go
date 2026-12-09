package converter

import (
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func profileInput(d *pb.ProfileDetailsInput) (profile.Presentation, error) {
	if d == nil {
		return profile.Presentation{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	return profile.Presentation{
		DisplayName: d.DisplayName,
		Headline:    d.Headline,
		About:       d.About,
		Location:    d.Location,
		Timezone:    d.Timezone,
		Links:       linksInput(d.Links),
	}, nil
}

func linksInput(links []*pb.ProfileLinkInput) []profile.Link {
	out := make([]profile.Link, 0, len(links))
	for _, link := range links {
		out = append(out, profile.Link{
			Label: link.GetLabel(),
			URL:   link.GetUrl(),
		})
	}

	return out
}

func profileDetails(d profile.Presentation) *pb.ProfileDetails {
	p := &pb.ProfileDetails{
		DisplayName: d.DisplayName,
		Headline:    d.Headline,
		About:       d.About,
		Location:    d.Location,
		Timezone:    d.Timezone,
	}
	for _, l := range d.Links {
		p.Links = append(p.Links, &pb.ProfileLink{
			Label: l.Label,
			Url:   l.URL,
		})
	}

	return p
}

func ProfileValue(s profile.Profile) *pb.CandidateProfile {
	return &pb.CandidateProfile{
		CandidateId:       s.ID.String(),
		IdentityId:        s.IdentityID.String(),
		Details:           profileDetails(s.Presentation),
		Lifecycle:         enumValue[pb.ProfileLifecycle](string(s.Lifecycle), "PROFILE_LIFECYCLE_", pb.ProfileLifecycle_value),
		SearchStatus:      enumValue[pb.JobSearchStatus](string(s.SearchStatus), "JOB_SEARCH_STATUS_", pb.JobSearchStatus_value),
		Visibility:        enumValue[pb.ProfileVisibility](string(s.Visibility), "PROFILE_VISIBILITY_", pb.ProfileVisibility_value),
		ContactVisibility: enumValue[pb.ContactVisibility](string(s.ContactVisibility), "CONTACT_VISIBILITY_", pb.ContactVisibility_value),
		Version:           s.Version,
		CreatedAt:         stamp(s.CreatedAt),
		UpdatedAt:         stamp(s.UpdatedAt),
	}
}

func Profile(p *profile.Profile) *pb.CandidateProfile {
	if p == nil {
		return nil
	}

	return ProfileValue((*p))
}
