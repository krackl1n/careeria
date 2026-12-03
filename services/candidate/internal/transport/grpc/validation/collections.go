package validation

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Collections(profiles profile.Config, skills skillset.Config, preferences preferences.Config) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, request any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		invalid := false
		switch r := request.(type) {
		case *pb.CreateProfileRequest:
			invalid = len(r.GetDetails().GetLinks()) > profiles.MaxLinks
		case *pb.UpdateProfileRequest:
			invalid = len(r.GetDetails().GetLinks()) > profiles.MaxLinks
		case *pb.SetSkillsRequest:
			invalid = len(r.GetSkills()) > skills.MaxSkills
		case *pb.UpdatePreferencesRequest:
			d := r.GetDetails()
			for _, items := range [][]string{d.GetDesiredRoles(), d.GetPreferredLocations()} {
				if len(items) > preferences.MaxItems {
					invalid = true
				}
			}
			if len(d.GetSeniorityLevels()) > preferences.MaxItems || len(d.GetEmploymentTypes()) > preferences.MaxItems || len(d.GetWorkFormats()) > preferences.MaxItems {
				invalid = true
			}
		}

		if invalid {
			return nil, status.Error(codes.InvalidArgument, "collection exceeds the configured limit")
		}

		return next(ctx, request)
	}
}
