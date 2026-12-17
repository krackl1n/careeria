package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	hiring "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/grpc/interceptor"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestContractValidationInterceptor(t *testing.T) {
	for _, tc := range []struct {
		name    string
		change  func(*hiring.ScheduleInterviewRequest)
		request proto.Message
		valid   bool
	}{
		{name: "valid schedule", valid: true},
		{
			name:   "invalid identity",
			change: func(r *hiring.ScheduleInterviewRequest) { r.ApplicationId = "invalid" },
		},
		{
			name:   "empty participants",
			change: func(r *hiring.ScheduleInterviewRequest) { r.Participants = nil },
		},
		{name: "duplicate participants", change: func(r *hiring.ScheduleInterviewRequest) {
			r.Participants = append(r.Participants, proto.Clone(r.Participants[0]).(*hiring.InterviewParticipantInput))
		}},
		{name: "reversed interval", change: func(r *hiring.ScheduleInterviewRequest) {
			r.ScheduledEndAt = timestamppb.New(r.ScheduledStartAt.AsTime().Add(-time.Hour))
		}},
		{
			name:   "missing start",
			change: func(r *hiring.ScheduleInterviewRequest) { r.ScheduledStartAt = nil },
		},
		{name: "missing participant role", change: func(r *hiring.ScheduleInterviewRequest) {
			r.Participants[0].Role = hiring.ParticipantRole_PARTICIPANT_ROLE_UNSPECIFIED
		}},
		{
			name:    "invalid score",
			request: &hiring.SubmitFeedbackRequest{InterviewId: uuid.NewString(), ExpectedVersion: 1, Score: 6},
		},
		{name: "missing expected version", request: &hiring.SendOfferRequest{OfferId: uuid.NewString()}},
		{
			name:    "actor comes from trusted context",
			request: &hiring.ApplyVacancyRequest{VacancyId: uuid.NewString(), CandidateId: uuid.NewString()},
			valid:   true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now().UTC()
			request := &hiring.ScheduleInterviewRequest{
				ApplicationId:    uuid.NewString(),
				InterviewType:    hiring.InterviewType_INTERVIEW_TYPE_TECHNICAL,
				Format:           hiring.MeetingFormat_MEETING_FORMAT_ONSITE,
				ScheduledStartAt: timestamppb.New(now.Add(time.Hour)),
				ScheduledEndAt:   timestamppb.New(now.Add(2 * time.Hour)),
				Participants:     []*hiring.InterviewParticipantInput{{IdentityId: uuid.NewString(), Role: hiring.ParticipantRole_PARTICIPANT_ROLE_INTERVIEWER}},
				Location:         "Office",
			}
			if tc.change != nil {
				tc.change(request)
			}
			var input proto.Message = request
			if tc.request != nil {
				input = tc.request
			}
			called := false
			_, err := interceptor.UnaryValidation()(
				t.Context(),
				input,
				&grpc.UnaryServerInfo{},
				func(context.Context, any) (any, error) { called = true; return nil, nil },
			)
			want := codes.InvalidArgument
			if tc.valid {
				want = codes.OK
			}
			if status.Code(err) != want || called != tc.valid {
				t.Fatalf("called=%v, error=%v", called, err)
			}
		})
	}
}
