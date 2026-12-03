package candidateprofile

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) UpdateProfile(ctx context.Context, in dto.UpdateProfile) (*profile.Profile, error) {
	if !in.Patch.DisplayName.Set && !in.Patch.Headline.Set && !in.Patch.About.Set && !in.Patch.Location.Set && !in.Patch.Timezone.Set && !in.Patch.Links.Set {
		return nil, domain.ErrInvalid
	}

	return s.changeProfile(ctx, in.Target, events.NewCandidateProfileChanged, func(p *profile.Profile) error {
		d := p.Presentation
		if in.Patch.DisplayName.Set {
			d.DisplayName = in.Patch.DisplayName.Value
		}

		if in.Patch.Headline.Set {
			d.Headline = in.Patch.Headline.Value
		}

		if in.Patch.About.Set {
			d.About = in.Patch.About.Value
		}

		if in.Patch.Location.Set {
			d.Location = in.Patch.Location.Value
		}

		if in.Patch.Timezone.Set {
			d.Timezone = in.Patch.Timezone.Value
		}

		if in.Patch.Links.Set {
			d.Links = in.Patch.Links.Value
		}

		return p.RevisePresentation(d, s.now())
	})
}
