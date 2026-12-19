package eligibility

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	candidatepb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	vacancypb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Candidates interface {
	GetResume(context.Context, *candidatepb.GetResumeRequest, ...grpc.CallOption) (*candidatepb.GetResumeResponse, error)
	GetMyProfile(context.Context, *candidatepb.GetMyProfileRequest, ...grpc.CallOption) (*candidatepb.GetMyProfileResponse, error)
}

type Vacancies interface {
	GetVacancyByID(context.Context, *vacancypb.GetVacancyByIDRequest, ...grpc.CallOption) (*vacancypb.GetVacancyByIDResponse, error)
}

type Client struct {
	candidates Candidates
	vacancies  Vacancies
}

func New(candidates Candidates, vacancies Vacancies) *Client {
	return &Client{candidates: candidates, vacancies: vacancies}
}

func (c *Client) RequireApplicable(ctx context.Context, actor, candidate, vacancy uuid.UUID) (domain.VacancySnapshot, error) {
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", actor.String()))
	profile, err := c.candidates.GetMyProfile(ctx, &candidatepb.GetMyProfileRequest{})
	if err != nil {
		return domain.VacancySnapshot{}, dependencyError("read candidate", err)
	}
	if profile == nil || profile.Profile == nil || profile.Profile.Profile == nil {
		return domain.VacancySnapshot{}, fmt.Errorf("candidate returned inconsistent profile")
	}
	entity := profile.Profile.Profile
	if entity.CandidateId != candidate.String() || entity.IdentityId != actor.String() {
		return domain.VacancySnapshot{}, fmt.Errorf("candidate does not belong to actor: %w", domain.ErrNotFound)
	}
	if entity.Lifecycle != candidatepb.ProfileLifecycle_PROFILE_LIFECYCLE_ACTIVE {
		return domain.VacancySnapshot{}, fmt.Errorf("candidate profile is not active: %w", domain.ErrIneligible)
	}
	result, err := c.vacancies.GetVacancyByID(ctx, &vacancypb.GetVacancyByIDRequest{VacancyId: vacancy.String(), View: vacancypb.VacancyView_VACANCY_VIEW_PUBLIC})
	if err != nil {
		return domain.VacancySnapshot{}, dependencyError("read published vacancy", err)
	}
	if result == nil || result.Vacancy == nil || result.Vacancy.GetPublicVacancy().GetVacancyId() != vacancy.String() {
		return domain.VacancySnapshot{}, fmt.Errorf("vacancy returned inconsistent data")
	}
	card := result.Vacancy.GetPublicVacancy()
	return domain.VacancySnapshot{VacancyTitle: card.GetDetails().GetTitle(), CompanyID: card.GetCompanyId(), CompanyName: card.GetCompanyName()}, nil
}

func dependencyError(operation string, err error) error {
	switch status.Code(err) {
	case codes.NotFound, codes.PermissionDenied:
		return fmt.Errorf("%s: %w", operation, domain.ErrNotFound)
	case codes.Canceled:
		return context.Canceled
	case codes.DeadlineExceeded:
		return context.DeadlineExceeded
	default:
		return fmt.Errorf("%s: dependency failed (%s)", operation, status.Code(err))
	}
}

func (c *Client) ResumeTitle(ctx context.Context, actor, candidate uuid.UUID, id, version string) (string, error) {
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", actor.String()))
	result, err := c.candidates.GetResume(ctx, &candidatepb.GetResumeRequest{ResumeId: id})
	if err != nil {
		return "", dependencyError("read resume", err)
	}
	doc, v := result.GetResume(), result.GetActiveVersion()
	if doc == nil || v == nil || doc.CandidateId != candidate.String() || doc.ResumeId != id ||
		doc.Lifecycle != candidatepb.ResumeLifecycle_RESUME_LIFECYCLE_ACTIVE || doc.GetActiveVersionId() != version ||
		v.ResumeId != id || v.ResumeVersionId != version || v.Status != candidatepb.ResumeVersionStatus_RESUME_VERSION_STATUS_READY {
		return "", domain.ErrIneligible
	}
	return doc.Title, nil
}
