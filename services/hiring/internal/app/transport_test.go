package app

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/closer"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/services/hiring/internal/config"
	access "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	o "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
	"github.com/krackl1n/careeria/services/hiring/internal/domain/policy"
	"github.com/krackl1n/careeria/services/hiring/internal/integrations/events"
	"github.com/krackl1n/careeria/services/hiring/internal/integrations/meeting"
	"github.com/krackl1n/careeria/services/hiring/internal/testutil"
	applicationcase "github.com/krackl1n/careeria/services/hiring/internal/usecase/application"
	interviewcase "github.com/krackl1n/careeria/services/hiring/internal/usecase/interview"
	offercase "github.com/krackl1n/careeria/services/hiring/internal/usecase/offer"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type transportFixture struct {
	applications pb.ApplicationServiceClient
	interviews   pb.InterviewServiceClient
	offers       pb.OfferServiceClient
	store        *testutil.Store
	authorizer   *testutil.Authorization
	clock        *testutil.Clock
	actor        uuid.UUID
	application  *a.JobApplication
	interview    *i.Interview
	offer        *o.JobOffer
}

func transportAPI(t *testing.T) *transportFixture {
	t.Helper()
	store := testutil.NewStore()
	auth := &testutil.Authorization{}
	clock := &testutil.Clock{Time: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)}
	actor := uuid.New()
	app, err := a.New(uuid.New(), uuid.New(), uuid.New(), actor, clock.Time)
	if err != nil {
		t.Fatal(err)
	}
	for _, stage := range []a.PipelineStage{a.StageScreening, a.StageInterview} {
		if err := app.ChangeStage(stage, actor, "screen", clock.Time); err != nil {
			t.Fatal(err)
		}
	}
	store.Apps[app.ID] = app
	it, err := i.Schedule(
		uuid.New(),
		app.ID,
		i.TypeTechnical,
		i.FormatOnsite,
		clock.Time.Add(time.Hour),
		clock.Time.Add(2*time.Hour),
		[]i.Participant{{UserID: actor, Role: i.RoleInterviewer}},
		"Office",
		clock.Time,
	)
	if err != nil {
		t.Fatal(err)
	}
	store.Interviews[it.ID] = it
	of, err := o.Create(uuid.New(), app.ID, 100, o.CurrencyRUB, "Senior", clock.Time.Add(48*time.Hour), clock.Time)
	if err != nil {
		t.Fatal(err)
	}
	store.Offers[of.ID] = of
	ids := testutil.IDs{}
	applicationService, err := applicationcase.NewService(
		testutil.Applications{S: store},
		testutil.Interviews{S: store},
		testutil.Outbox{S: store},
		auth,
		policy.NewOfferEligibilityPolicy(),
		store,
		events.NewFactory(ids),
		clock,
		ids,
		testutil.Eligibility{},
	)
	if err != nil {
		t.Fatal(err)
	}
	rooms := meeting.Client{Registry: meeting.NewRoomStrategy(meeting.NewOnsiteStrategy(""))}
	interviewService, err := interviewcase.NewService(
		testutil.Interviews{S: store},
		testutil.Applications{S: store},
		rooms,
		testutil.Outbox{S: store},
		auth,
		store,
		events.NewFactory(ids),
		clock,
		ids,
	)
	if err != nil {
		t.Fatal(err)
	}
	offerService, err := offercase.NewService(
		testutil.Offers{S: store},
		testutil.Applications{S: store},
		testutil.Outbox{S: store},
		auth,
		store,
		events.NewFactory(ids),
		clock,
		ids,
		testutil.Interviews{S: store},
		policy.NewOfferEligibilityPolicy(),
	)
	if err != nil {
		t.Fatal(err)
	}
	application, err := New(&Dependencies{
		Config: config.Config{GRPCServer: grpcserver.Config{Addr: "127.0.0.1:0"}},
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Closer: closer.New(),
	})
	if err != nil {
		t.Fatal(err)
	}
	application.applicationService = applicationService
	application.interviewService = interviewService
	application.offerService = offerService
	server, err := application.GRPCServer()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{
		"careeria.hiring.v1.ApplicationService": 9,
		"careeria.hiring.v1.InterviewService":   7,
		"careeria.hiring.v1.OfferService":       7,
	} {
		info, ok := server.GRPC().GetServiceInfo()[name]
		if !ok || len(info.Methods) != want {
			t.Fatalf("service %s not fully registered", name)
		}
	}
	listener := bufconn.Listen(1 << 20)
	done := make(chan error, 1)
	go func() { done <- server.GRPC().Serve(listener) }()
	t.Cleanup(func() {
		server.GRPC().Stop()
		_ = listener.Close()
		if err := <-done; err != nil && err != grpc.ErrServerStopped {
			t.Error(err)
		}
	})
	connection, err := grpc.NewClient(
		"passthrough:///hiring",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	return &transportFixture{
		applications: pb.NewApplicationServiceClient(connection),
		interviews:   pb.NewInterviewServiceClient(connection),
		offers:       pb.NewOfferServiceClient(connection),
		store:        store,
		authorizer:   auth,
		clock:        clock,
		actor:        actor,
		application:  app,
		interview:    it,
		offer:        of,
	}
}

func (f *transportFixture) context(t *testing.T) context.Context {
	return metadata.AppendToOutgoingContext(t.Context(), "x-principal-sub", f.actor.String())
}

func (f *transportFixture) evidence(t *testing.T) {
	t.Helper()
	feedback, err := i.NewFeedback(f.actor, 4, "good", f.clock.Time)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.interview.SubmitFeedback(feedback, f.clock.Time); err != nil {
		t.Fatal(err)
	}
	if err := f.interview.Complete(f.clock.Time); err != nil {
		t.Fatal(err)
	}
}

func (f *transportFixture) pending(t *testing.T, sent bool) {
	t.Helper()
	if err := f.application.MarkOfferPending(f.actor, f.clock.Time); err != nil {
		t.Fatal(err)
	}
	if sent {
		if err := f.offer.Send(f.clock.Time); err != nil {
			t.Fatal(err)
		}
	}
}

func TestApplyVacancyRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				result, err := f.applications.ApplyVacancy(f.context(t), &pb.ApplyVacancyRequest{VacancyId: uuid.NewString(), CandidateId: uuid.NewString()})
				if err == nil {
					if _, err := uuid.Parse(result.ApplicationId); err != nil || len(f.store.Apps) != 2 {
						t.Fatal("created application lost")
					}
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestChangeStageRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				f.evidence(t)
				_, err := f.applications.ChangeStage(
					f.context(t),
					&pb.ChangeStageRequest{
						ApplicationId:   f.application.ID.String(),
						ExpectedVersion: f.application.Version,
						Stage:           pb.PipelineStage_PIPELINE_STAGE_OFFER_PENDING,
						Reason:          "offer",
					},
				)
				if err == nil && f.store.Apps[f.application.ID].CurrentStage != a.StageOfferPending {
					t.Fatal("stage lost")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestRejectApplicationRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				_, err := f.applications.RejectApplication(
					f.context(t),
					&pb.RejectApplicationRequest{
						ApplicationId:   f.application.ID.String(),
						ExpectedVersion: f.application.Version,
						Code:            pb.RejectCode_REJECT_CODE_NOT_QUALIFIED,
						Comment:         "skill mismatch",
					},
				)
				if err == nil && f.store.Apps[f.application.ID].CurrentStage != a.StageRejected {
					t.Fatal("rejection lost")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestWithdrawApplicationRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				_, err := f.applications.WithdrawApplication(
					f.context(t),
					&pb.WithdrawApplicationRequest{
						ApplicationId:   f.application.ID.String(),
						ExpectedVersion: f.application.Version,
						Reason:          "withdraw",
					},
				)
				if err == nil && f.store.Apps[f.application.ID].CurrentStage != a.StageWithdrawn {
					t.Fatal("withdrawal lost")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestGetApplicationRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				result, err := f.applications.GetApplication(f.context(t), &pb.GetApplicationRequest{ApplicationId: f.application.ID.String()})
				if err == nil && (result.Application.Id != f.application.ID.String() || result.Application.CurrentStage != pb.PipelineStage_PIPELINE_STAGE_INTERVIEW || !result.Application.CreatedAt.AsTime().Equal(f.clock.Time)) {
					t.Fatal("application conversion lost data")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestGetPipelineHistoryRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				result, err := f.applications.GetPipelineHistory(f.context(t), &pb.GetPipelineHistoryRequest{ApplicationId: f.application.ID.String()})
				if err == nil && (len(result.Transitions) != 3 || result.Transitions[0].FromStage != pb.PipelineStage_PIPELINE_STAGE_UNSPECIFIED || result.Application.CreatedAt == nil || result.Application.UpdatedAt == nil) {
					t.Fatal("history conversion lost data")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestScheduleInterviewRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				result, err := f.interviews.ScheduleInterview(
					f.context(t),
					&pb.ScheduleInterviewRequest{
						ApplicationId:    f.application.ID.String(),
						InterviewType:    pb.InterviewType_INTERVIEW_TYPE_SYSTEM_DESIGN,
						Format:           pb.MeetingFormat_MEETING_FORMAT_ONSITE,
						ScheduledStartAt: timestamppb.New(f.clock.Time.Add(time.Hour)),
						ScheduledEndAt:   timestamppb.New(f.clock.Time.Add(2 * time.Hour)),
						Participants:     []*pb.InterviewParticipantInput{{IdentityId: f.actor.String(), Role: pb.ParticipantRole_PARTICIPANT_ROLE_LEAD_INTERVIEWER}},
						Location:         "Office 2",
					},
				)
				if err == nil {
					entity := f.store.Interviews[uuid.MustParse(result.InterviewId)]
					if entity == nil || entity.InterviewType != i.TypeSystemDesign || entity.MeetingRoomURL != "Office 2" {
						t.Fatal("interview conversion lost data")
					}
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestCompleteInterviewRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				_, err := f.interviews.CompleteInterview(
					f.context(t),
					&pb.CompleteInterviewRequest{InterviewId: f.interview.ID.String(), ExpectedVersion: 1},
				)
				if err == nil && f.store.Interviews[f.interview.ID].Status != i.StatusCompleted {
					t.Fatal("completion lost")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestCancelInterviewRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				_, err := f.interviews.CancelInterview(
					f.context(t),
					&pb.CancelInterviewRequest{InterviewId: f.interview.ID.String(), ExpectedVersion: 1, Reason: "cancel"},
				)
				if err == nil && f.store.Interviews[f.interview.ID].Status != i.StatusCancelled {
					t.Fatal("cancellation lost")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestSubmitFeedbackRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				_, err := f.interviews.SubmitFeedback(
					f.context(t),
					&pb.SubmitFeedbackRequest{InterviewId: f.interview.ID.String(), ExpectedVersion: 1, Score: 4, Notes: "good"},
				)
				if err == nil {
					entity := f.store.Interviews[f.interview.ID]
					if len(entity.Feedbacks) != 1 || entity.Feedbacks[0].InterviewerUserID != f.actor || entity.Feedbacks[0].Notes != "good" {
						t.Fatal("feedback conversion lost data")
					}
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestGetInterviewRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				f.evidence(t)
				result, err := f.interviews.GetInterview(f.context(t), &pb.GetInterviewRequest{InterviewId: f.interview.ID.String()})
				if err == nil && (result.Interview.Id != f.interview.ID.String() || len(result.Interview.Participants) != 1 || len(result.Interview.Feedback) != 1 || result.Interview.Feedback[0].Score != 4) {
					t.Fatal("interview response lost data")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestListInterviewsByApplicationRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				result, err := f.interviews.ListInterviewsByApplication(f.context(t), &pb.ListInterviewsByApplicationRequest{ApplicationId: f.application.ID.String()})
				if err == nil && (len(result.Interviews) != 1 || result.Interviews[0].Id != f.interview.ID.String()) {
					t.Fatal("interview list lost data")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestGetMeetingAccessRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				result, err := f.interviews.GetMeetingAccess(f.context(t), &pb.GetMeetingAccessRequest{InterviewId: f.interview.ID.String()})
				if err == nil && (result.JoinUrl != "Office" || result.Instructions == "" || result.Token != "") {
					t.Fatal("onsite access lost data")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestCreateOfferRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				f.evidence(t)
				delete(f.store.Offers, f.offer.ID)
				result, err := f.offers.CreateOffer(
					f.context(t),
					&pb.CreateOfferRequest{
						ApplicationId:              f.application.ID.String(),
						ExpectedApplicationVersion: f.application.Version,
						Compensation:               1234,
						Currency:                   "USD",
						Grade:                      "Staff",
						ExpiresAt:                  timestamppb.New(f.clock.Time.Add(48 * time.Hour)),
					},
				)
				if err == nil {
					entity := f.store.Offers[uuid.MustParse(result.OfferId)]
					if entity == nil || entity.Compensation != 1234 || entity.Currency != o.CurrencyUSD || entity.Grade != "Staff" {
						t.Fatal("offer conversion lost data")
					}
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestSendOfferRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				f.evidence(t)
				f.pending(t, false)
				_, err := f.offers.SendOffer(f.context(t), &pb.SendOfferRequest{OfferId: f.offer.ID.String(), ExpectedVersion: 1})
				if err == nil && f.store.Offers[f.offer.ID].Status != o.StatusSent {
					t.Fatal("send lost")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestAcceptOfferRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				f.pending(t, true)
				_, err := f.offers.AcceptOffer(
					f.context(t),
					&pb.AcceptOfferRequest{
						OfferId:                    f.offer.ID.String(),
						ExpectedVersion:            f.offer.Version,
						ExpectedApplicationVersion: f.application.Version,
					},
				)
				if err == nil && (f.store.Offers[f.offer.ID].Status != o.StatusAccepted || f.store.Apps[f.application.ID].CurrentStage != a.StageOfferAccepted) {
					t.Fatal("acceptance lost")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestDeclineOfferRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				f.pending(t, true)
				_, err := f.offers.DeclineOffer(
					f.context(t),
					&pb.DeclineOfferRequest{
						OfferId:                    f.offer.ID.String(),
						ExpectedVersion:            f.offer.Version,
						ExpectedApplicationVersion: f.application.Version,
						Reason:                     "decline",
					},
				)
				if err == nil && (f.store.Offers[f.offer.ID].Status != o.StatusDeclined || f.store.Apps[f.application.ID].CurrentStage != a.StageInterview) {
					t.Fatal("decline lost")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestRevokeOfferRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				f.pending(t, false)
				_, err := f.offers.RevokeOffer(
					f.context(t),
					&pb.RevokeOfferRequest{
						OfferId:                    f.offer.ID.String(),
						ExpectedVersion:            1,
						ExpectedApplicationVersion: f.application.Version,
						Reason:                     "revoke",
					},
				)
				if err == nil && (f.store.Offers[f.offer.ID].Status != o.StatusRevoked || f.store.Apps[f.application.ID].CurrentStage != a.StageInterview) {
					t.Fatal("revocation lost")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestGetOfferRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				result, err := f.offers.GetOffer(f.context(t), &pb.GetOfferRequest{OfferId: f.offer.ID.String()})
				if err == nil && (result.Offer.Id != f.offer.ID.String() || result.Offer.Compensation != 100 || result.Offer.Currency != "RUB") {
					t.Fatal("offer response lost data")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestGetOfferByApplicationRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied bool
		want   codes.Code
	}{{"success", false, codes.OK}, {"denied", true, codes.PermissionDenied}} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			err := (func(t *testing.T, f *transportFixture) error {
				result, err := f.offers.GetOfferByApplication(f.context(t), &pb.GetOfferByApplicationRequest{ApplicationId: f.application.ID.String()})
				if err == nil && result.Offer.Id != f.offer.ID.String() {
					t.Fatal("latest offer lost")
				}
				return err
			})(t, f)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
		})
	}
}

func TestRPCGuards(t *testing.T) {
	for _, tc := range []struct {
		name    string
		header  []string
		denied  bool
		offline bool
		version int64
		id      string
		want    codes.Code
	}{
		{name: "valid", header: []string{"actor"}, version: 3, want: codes.OK},
		{name: "missing principal", version: 3, want: codes.Unauthenticated},
		{
			name:    "duplicate principal",
			header:  []string{"actor", "actor"},
			version: 3,
			want:    codes.Unauthenticated,
		},
		{name: "invalid principal", header: []string{"not-uuid"}, version: 3, want: codes.Unauthenticated},
		{
			name:    "zero principal",
			header:  []string{uuid.Nil.String()},
			version: 3,
			want:    codes.Unauthenticated,
		},
		{name: "blank principal", header: []string{" "}, version: 3, want: codes.Unauthenticated},
		{
			name:    "invalid request",
			header:  []string{"actor"},
			version: 3,
			id:      "bad",
			want:    codes.InvalidArgument,
		},
		{name: "zero version", header: []string{"actor"}, want: codes.InvalidArgument},
		{name: "stale version", header: []string{"actor"}, version: 1, want: codes.Aborted},
		{name: "denied", header: []string{"actor"}, version: 3, denied: true, want: codes.PermissionDenied},
		{
			name:    "authorization offline",
			header:  []string{"actor"},
			version: 3,
			offline: true,
			want:    codes.Unavailable,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := transportAPI(t)
			if tc.denied {
				f.authorizer.Err = access.ErrDenied
			}
			if tc.offline {
				f.authorizer.Err = access.ErrUnavailable
			}
			md := metadata.MD{}
			for _, value := range tc.header {
				if value == "actor" {
					value = f.actor.String()
				}
				md.Append("x-principal-sub", value)
			}
			id := tc.id
			if id == "" {
				id = f.application.ID.String()
			}
			_, err := f.applications.WithdrawApplication(
				metadata.NewOutgoingContext(t.Context(), md),
				&pb.WithdrawApplicationRequest{ApplicationId: id, ExpectedVersion: tc.version},
			)
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
			if tc.want != codes.OK && (f.store.Apps[f.application.ID].Version != 3 || len(f.store.Messages) != 0) {
				t.Fatal("rejected request changed state")
			}
			if tc.want == codes.Aborted {
				details := status.Convert(err).Details()
				if len(details) != 1 {
					t.Fatal("application error details lost")
				}
				info, ok := details[0].(*errdetails.ErrorInfo)
				if !ok || info.Domain != "careeria.hiring" || info.Reason != "application_version_conflict" {
					t.Fatalf("unexpected details: %v", details)
				}
			}
		})
	}
}

func TestGRPCServerDependencies(t *testing.T) {
	for _, tc := range []struct {
		name        string
		application bool
		interview   bool
		offer       bool
		want        bool
	}{
		{name: "application authorizer missing"},
		{name: "interview authorizer missing", application: true},
		{name: "offer authorizer missing", application: true, interview: true},
		{name: "all authorizers provided", application: true, interview: true, offer: true, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			auth := &testutil.Authorization{}
			options := []Option{WithMeetingRooms(meeting.Client{Registry: meeting.NewRoomStrategy(meeting.NewOnsiteStrategy(""))})}
			if tc.application {
				options = append(options, WithApplicationAuthorizer(auth))
			}
			if tc.interview {
				options = append(options, WithInterviewAuthorizer(auth))
			}
			if tc.offer {
				options = append(options, WithOfferAuthorizer(auth))
			}
			application, err := New(&Dependencies{
				Config: config.Config{GRPCServer: grpcserver.Config{Addr: "127.0.0.1:0"}},
				Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
				Closer: closer.New(),
			}, options...)
			if err != nil {
				t.Fatal(err)
			}
			server, err := application.GRPCServer()
			if (err == nil) != tc.want {
				t.Fatalf("server=%v, error=%v", server, err)
			}
			if !tc.want && application.grpcServer != nil {
				t.Fatal("partially initialized server was cached")
			}
			if server != nil {
				server.GRPC().Stop()
			}
		})
	}
}
