package eligibility

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	candidatepb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	vacancypb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Relationships struct {
	Client       *Client
	Applications interface {
		GetByID(context.Context, uuid.UUID) (*domain.JobApplication, error)
	}
}

// Application IDs never come with a trusted candidate or employer scope.
func (r Relationships) ApplicationRole(ctx context.Context, actor, id uuid.UUID) (string, error) {
	app, err := r.Applications.GetByID(ctx, id)
	if err != nil {
		return "", err
	}
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", actor.String()))
	p, err := r.Client.candidates.GetMyProfile(ctx, &candidatepb.GetMyProfileRequest{})
	if err != nil && status.Code(err) != codes.NotFound {
		return "", dependencyError("read applicant", err)
	}
	if err == nil {
		profile := p.GetProfile().GetProfile()
		if profile == nil || profile.IdentityId != actor.String() {
			return "", fmt.Errorf("candidate returned inconsistent profile")
		}
		if profile.CandidateId == app.CandidateID.String() && profile.Lifecycle == candidatepb.ProfileLifecycle_PROFILE_LIFECYCLE_ACTIVE {
			return "applicant", nil
		}
	}
	// The company view requires current membership and a private read permission.
	result, err := r.Client.vacancies.GetVacancyByID(ctx, &vacancypb.GetVacancyByIDRequest{
		VacancyId: app.VacancyID.String(), View: vacancypb.VacancyView_VACANCY_VIEW_COMPANY,
	})
	if err != nil {
		return "", dependencyError("read employer vacancy", err)
	}
	v := result.GetVacancy().GetCompanyVacancy()
	if v.GetCard().GetVacancyId() != app.VacancyID.String() {
		return "", fmt.Errorf("vacancy returned inconsistent result")
	}
	if v.AuthorId == actor.String() {
		return "vacancy_author", nil
	}
	return "", nil
}
