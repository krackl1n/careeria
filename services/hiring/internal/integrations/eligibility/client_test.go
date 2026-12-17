package eligibility

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	candidatepb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	vacancypb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type candidateStub struct {
	result *candidatepb.GetMyProfileResponse
	err    error
	actor  uuid.UUID
	t      *testing.T
}

func (s candidateStub) GetMyProfile(ctx context.Context, _ *candidatepb.GetMyProfileRequest, _ ...grpc.CallOption) (*candidatepb.GetMyProfileResponse, error) {
	md, _ := metadata.FromOutgoingContext(ctx)
	if values := md.Get("x-principal-sub"); len(values) != 1 || values[0] != s.actor.String() {
		s.t.Fatal("actor missing")
	}
	return s.result, s.err
}

type vacancyStub struct {
	id    uuid.UUID
	err   error
	calls *int
}

func (s vacancyStub) GetVacancyByID(_ context.Context, request *vacancypb.GetVacancyByIDRequest, _ ...grpc.CallOption) (*vacancypb.GetVacancyByIDResponse, error) {
	*s.calls++
	if request.View != vacancypb.VacancyView_VACANCY_VIEW_PUBLIC {
		panic("public view required")
	}
	return &vacancypb.GetVacancyByIDResponse{Vacancy: &vacancypb.Vacancy{Representation: &vacancypb.Vacancy_PublicVacancy{PublicVacancy: &vacancypb.VacancyCard{VacancyId: s.id.String()}}}}, s.err
}
func TestRequireApplicable(t *testing.T) {
	for _, tc := range []struct {
		name           string
		candidateError error
		vacancyError   error
		archived       bool
		foreign        bool
		mismatch       bool
		want           error
		failure        bool
		vacancyCalls   int
	}{
		{name: "own active profile and published vacancy", vacancyCalls: 1},
		{name: "missing profile", candidateError: status.Error(codes.NotFound, "missing"), want: domain.ErrNotFound, failure: true},
		{name: "archived profile", archived: true, want: domain.ErrIneligible, failure: true},
		{name: "another candidate", foreign: true, want: domain.ErrNotFound, failure: true},
		{name: "closed or missing vacancy", vacancyError: status.Error(codes.NotFound, "missing"), want: domain.ErrNotFound, failure: true, vacancyCalls: 1},
		{name: "candidate outage", candidateError: status.Error(codes.Unavailable, "offline"), failure: true},
		{name: "vacancy outage", vacancyError: status.Error(codes.Unavailable, "offline"), failure: true, vacancyCalls: 1},
		{name: "wrong vacancy response", mismatch: true, failure: true, vacancyCalls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actor, candidate, vacancy := uuid.New(), uuid.New(), uuid.New()
			profile := &candidatepb.CandidateProfile{CandidateId: candidate.String(), IdentityId: actor.String(), Lifecycle: candidatepb.ProfileLifecycle_PROFILE_LIFECYCLE_ACTIVE}
			if tc.archived {
				profile.Lifecycle = candidatepb.ProfileLifecycle_PROFILE_LIFECYCLE_ARCHIVED
			}
			if tc.foreign {
				profile.CandidateId = uuid.NewString()
			}
			resultID := vacancy
			if tc.mismatch {
				resultID = uuid.New()
			}
			calls := 0
			client := New(candidateStub{result: &candidatepb.GetMyProfileResponse{Profile: &candidatepb.MyProfile{Profile: profile}}, err: tc.candidateError, actor: actor, t: t}, vacancyStub{id: resultID, err: tc.vacancyError, calls: &calls})
			err := client.RequireApplicable(t.Context(), actor, candidate, vacancy)
			if (err != nil) != tc.failure || (tc.want != nil && !errors.Is(err, tc.want)) || calls != tc.vacancyCalls {
				t.Fatalf("error=%v, calls=%d", err, calls)
			}
			if err != nil && status.Code(err) != codes.Unknown {
				t.Fatal("raw provider status leaked")
			}
		})
	}
}
