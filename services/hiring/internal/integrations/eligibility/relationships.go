package eligibility

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	candidatepb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	companypb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	vacancypb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	interview "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Relationships struct {
	Memberships companypb.MembershipServiceClient
	Client      *Client
	Interviews  interface {
		GetByID(context.Context, uuid.UUID) (*interview.Interview, error)
	}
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
	if app.ReviewCompanyID != "" && (app.CurrentStage == domain.StageScreening || app.CurrentStage == domain.StageTechAssessment) {
		ok, err := r.IsManager(ctx, actor, app.ReviewCompanyID)
		if err != nil {
			return "", err
		}
		if ok {
			return "reviewer", nil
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

func (r Relationships) IsManager(ctx context.Context, actor uuid.UUID, company string) (bool, error) {
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", actor.String()))
	res, err := r.Memberships.ListMyMemberships(ctx, &companypb.ListMyMembershipsRequest{})
	if err != nil {
		return false, err
	}
	for _, m := range res.GetMembers() {
		if m.GetIdentityId() == actor.String() && m.GetCompanyId() == company && m.GetStatus() == companypb.MemberStatus_MEMBER_STATUS_ACTIVE && m.GetRole() == companypb.MemberRole_MEMBER_ROLE_HIRING_MANAGER {
			return true, nil
		}
	}
	return false, nil
}

func (r Relationships) ReviewVacancy(ctx context.Context, actor, id uuid.UUID) (string, string, error) {
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", actor.String()))
	res, err := r.Client.vacancies.GetVacancyByID(ctx, &vacancypb.GetVacancyByIDRequest{VacancyId: id.String(), View: vacancypb.VacancyView_VACANCY_VIEW_COMPANY})
	if err != nil {
		return "", "", err
	}
	v := res.GetVacancy().GetCompanyVacancy()
	if v.GetAuthorId() != actor.String() || v.GetCard().GetVacancyId() != id.String() || v.GetCard().GetCompanyId() == "" {
		return "", "", fmt.Errorf("inconsistent review vacancy")
	}
	return v.GetCard().GetCompanyId(), v.GetCard().GetDetails().GetTitle(), nil
}

func (r Relationships) InterviewPermission(ctx context.Context, actor, id uuid.UUID, permission string) (bool, error) {
	it, err := r.Interviews.GetByID(ctx, id)
	if err != nil {
		return false, err
	}
	for _, p := range it.Participants {
		if p.UserID != actor {
			continue
		}
		role, err := r.ApplicationRole(ctx, actor, it.ApplicationID)
		if err != nil {
			return false, err
		}
		if p.Role == interview.RoleCandidate {
			return role == "applicant" && permission == "access_interview", nil
		}
		return role == "vacancy_author" && (permission == "access_interview" || (permission == "submit_feedback" && p.Role.CanEvaluate())), nil
	}
	return false, nil
}
