package repository_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/testutil/grpctest"
)

func TestAssessmentGRPCLifecycle(t *testing.T) {
	for _, tc := range []struct {
		name      string
		kind      pb.AssessmentType
		manual    bool
		wantScore uint32
	}{
		{name: "practical code", kind: pb.AssessmentType_ASSESSMENT_TYPE_PRACTICAL_CODE, wantScore: 10000},
		{name: "live coding", kind: pb.AssessmentType_ASSESSMENT_TYPE_LIVE_CODING, manual: true, wantScore: 8250},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServices(t)
			ext := f.external
			server := grpctest.New(t, f.templates, f.sessions, nil)
			templates := pb.NewAssessmentTemplateServiceClient(server.Conn)
			sessions := pb.NewSessionExecutionServiceClient(server.Conn)
			recruiter := grpctest.As(t.Context(), ext.recruiter)
			candidate := grpctest.As(t.Context(), ext.candidateIdentity)
			reviewer := grpctest.As(t.Context(), ext.reviewers[0])

			created, err := templates.CreateTemplate(recruiter, &pb.CreateTemplateRequest{
				CreateRequestId: uuid.NewString(),
				CompanyId:       ext.company.String(),
				Title:           "Go assessment",
			})
			requireError(t, err, nil)
			parent := created.GetTemplate()
			if parent.GetCompanyId() != ext.company.String() || created.GetRevision().GetOrdinal() != 1 ||
				created.GetRevision().GetScoringPolicy() != nil || created.GetRevision().PassingThresholdBasisPoints != nil {
				t.Fatalf("unexpected initial revision %v", created)
			}

			renamed, err := templates.UpdateTemplate(recruiter, &pb.UpdateTemplateRequest{
				TemplateId:      parent.GetId(),
				ExpectedVersion: parent.GetVersion(),
				Title:           "Go backend",
			})
			requireError(t, err, nil)
			got, err := templates.GetTemplate(recruiter, &pb.GetTemplateRequest{TemplateId: parent.GetId()})
			requireError(t, err, nil)
			if !proto.Equal(got.GetTemplate(), renamed.GetTemplate()) || got.GetTemplate().GetTitle() != "Go backend" {
				t.Fatal("updated template did not round trip")
			}

			list, err := templates.ListCompanyTemplates(recruiter, &pb.ListCompanyTemplatesRequest{CompanyId: ext.company.String()})
			requireError(t, err, nil)
			if len(list.GetTemplates()) != 1 || list.GetTemplates()[0].GetId() != parent.GetId() {
				t.Fatal("wrong template listing")
			}

			draft, err := templates.CreateRevision(recruiter, &pb.CreateRevisionRequest{
				TemplateId:              parent.GetId(),
				CreateRequestId:         uuid.NewString(),
				ExpectedTemplateVersion: renamed.GetTemplate().GetVersion(),
			})
			requireError(t, err, nil)
			if draft.GetTemplateVersion() != renamed.GetTemplate().GetVersion()+1 || draft.GetRevision().GetOrdinal() != 2 {
				t.Fatal("revision version or ordinal lost")
			}

			first, err := templates.ListRevisions(recruiter, &pb.ListRevisionsRequest{TemplateId: parent.GetId(), PageSize: 1})
			requireError(t, err, nil)
			if len(first.GetRevisions()) != 1 || first.GetNextPageToken() == "" || first.GetRevisions()[0].GetOrdinal() != 2 {
				t.Fatal("missing revision continuation")
			}
			second, err := templates.ListRevisions(recruiter, &pb.ListRevisionsRequest{
				TemplateId: parent.GetId(),
				PageToken:  first.GetNextPageToken(),
			})
			requireError(t, err, nil)
			if len(second.GetRevisions()) != 1 || second.GetNextPageToken() != "" || second.GetRevisions()[0].GetOrdinal() != 1 {
				t.Fatal("incorrect revision cursor")
			}

			var reviewers []string
			policy := &pb.ScoringPolicyInput{
				AlgorithmVersion: "v1",
				Strategy:         &pb.ScoringPolicyInput_StrictAuto{StrictAuto: &pb.StrictAutoScoringInput{}},
			}
			if tc.manual {
				reviewers = []string{ext.reviewers[0].String()}
				policy.Strategy = &pb.ScoringPolicyInput_LiveCodingRubric{
					LiveCodingRubric: &pb.LiveCodingRubricInput{Criteria: []*pb.ScoringCriterionInput{
						{Key: "quality", Title: "Quality", WeightBasisPoints: 10000},
					}},
				}
			}

			taskID, fileID := uuid.NewString(), uuid.NewString()
			edited, err := templates.UpdateRevision(recruiter, &pb.UpdateRevisionRequest{
				TemplateId:      parent.GetId(),
				RevisionId:      draft.GetRevision().GetId(),
				ExpectedVersion: draft.GetRevision().GetVersion(),
				Configuration: &pb.DraftRevisionInput{
					AssessmentType:              tc.kind,
					ScoringPolicy:               policy,
					TimeLimitMinutes:            proto.Uint32(10),
					PassingThresholdBasisPoints: proto.Uint32(0),
				},
				Tasks: []*pb.AssessmentTaskInput{{
					Id:                 taskID,
					Title:              "Go",
					Instructions:       "Implement a function",
					TestSuiteFileId:    &fileID,
					MaxScoreHundredths: 9999999999,
					AllowedLanguages:   []string{"go"},
				}},
			})
			requireError(t, err, nil)
			published, err := templates.PublishRevision(recruiter, &pb.PublishRevisionRequest{
				TemplateId:      parent.GetId(),
				RevisionId:      edited.GetRevision().GetId(),
				ExpectedVersion: edited.GetRevision().GetVersion(),
			})
			requireError(t, err, nil)
			revisionReq := &pb.GetRevisionRequest{TemplateId: parent.GetId(), RevisionId: published.GetRevision().GetId()}
			retrieved, err := templates.GetRevision(recruiter, revisionReq)
			requireError(t, err, nil)
			source := retrieved.GetRevision()
			if !proto.Equal(source, published.GetRevision()) || source.PassingThresholdBasisPoints == nil ||
				source.GetStatus() != pb.RevisionStatus_REVISION_STATUS_PUBLISHED ||
				len(source.GetTasks()) != 1 || source.Tasks[0].GetTestSuiteFileId() != fileID || source.Tasks[0].GetMaxScoreHundredths() != 9999999999 {
				t.Fatalf("revision lost fields %v", source)
			}
			_, err = templates.GetRevision(candidate, revisionReq)
			if status.Code(err) != codes.NotFound {
				t.Fatalf("candidate read hidden tests: %v", err)
			}

			assigned, err := sessions.AssignAssessment(recruiter, &pb.AssignAssessmentRequest{
				CreateRequestId:     uuid.NewString(),
				RevisionId:          source.GetId(),
				CandidateId:         ext.candidateProfile.String(),
				ApplicationId:       ext.application.String(),
				ReviewerIdentityIds: reviewers,
				ValidUntil:          timestamppb.New(f.clock.value.Add(time.Hour)),
			})
			requireError(t, err, nil)
			current := assigned.GetSession()
			my, err := sessions.GetMyAssignedAssessments(candidate, &pb.GetMyAssignedAssessmentsRequest{
				Statuses: []pb.SessionStatus{pb.SessionStatus_SESSION_STATUS_SCHEDULED},
			})
			requireError(t, err, nil)
			if len(my.GetAssessments()) != 1 || !proto.Equal(current, my.Assessments[0].GetSession()) ||
				current.GetCandidateId() != ext.candidateProfile.String() || current.GetStartedAt() != nil {
				t.Fatalf("invalid assignment %v", my)
			}
			details, err := sessions.GetSessionDetails(candidate, &pb.GetSessionDetailsRequest{SessionId: current.GetId()})
			requireError(t, err, nil)
			if len(details.GetTasks()) != 0 {
				t.Fatal("scheduled session exposed tasks")
			}

			started, err := sessions.StartSession(candidate, &pb.StartSessionRequest{
				SessionId:       current.GetId(),
				ExpectedVersion: current.GetVersion(),
			})
			requireError(t, err, nil)
			current = started.GetSession()
			if len(started.GetTasks()) != 1 || started.GetTasks()[0].GetId() != taskID ||
				current.GetExpiresAt().AsTime().Sub(current.GetStartedAt().AsTime()) != 10*time.Minute ||
				strings.Contains(protojson.Format(started), fileID) {
				t.Fatal("wrong execution window or task visibility")
			}

			room, err := sessions.InitializeLiveCoding(candidate, &pb.InitializeLiveCodingRequest{SessionId: current.GetId()})
			if tc.manual {
				requireError(t, err, nil)
				if room.GetAccess().GetRoomName() != current.GetId() || room.GetAccess().GetParticipantToken() == "" ||
					!proto.Equal(room.GetAccess().GetExpiresAt(), current.GetExpiresAt()) {
					t.Fatal("unexpected room access")
				}
			} else if status.Code(err) != codes.FailedPrecondition {
				t.Fatalf("practical code room: %v", err)
			}

			request := &pb.SubmitTaskSolutionRequest{
				SessionId:              current.GetId(),
				TaskId:                 taskID,
				CreateRequestId:        uuid.NewString(),
				ExpectedSessionVersion: current.GetVersion(),
				Language:               "go",
				SourceCode:             "source-only-marker",
			}
			attempt, err := sessions.SubmitTaskSolution(candidate, request)
			requireError(t, err, nil)
			replayed, err := sessions.SubmitTaskSolution(candidate, request)
			requireError(t, err, nil)
			if !proto.Equal(attempt, replayed) || attempt.GetSubmission().GetStatus() != pb.SubmissionStatus_SUBMISSION_STATUS_PENDING {
				t.Fatal("submission not idempotent")
			}

			finalized, err := sessions.FinalizeSession(candidate, &pb.FinalizeSessionRequest{
				SessionId:       current.GetId(),
				ExpectedVersion: attempt.GetSessionVersion(),
			})
			requireError(t, err, nil)
			version := finalized.GetSession().GetVersion()

			_, err = sessions.CalculateSessionScore(recruiter, &pb.CalculateSessionScoreRequest{
				SessionId:       current.GetId(),
				ExpectedVersion: version,
			})
			if status.Code(err) != codes.FailedPrecondition {
				t.Fatalf("premature score: %v", err)
			}

			_, err = f.runner.DispatchBatch(t.Context(), 10)
			requireError(t, err, nil)
			_, _, err = f.runner.ReconcileBatch(t.Context(), 10, nil)
			requireError(t, err, nil)
			polled, err := sessions.PollSubmissionResult(candidate, &pb.PollSubmissionResultRequest{
				SessionId:    current.GetId(),
				SubmissionId: attempt.GetSubmission().GetId(),
			})
			requireError(t, err, nil)
			if polled.GetSubmission().GetStatus() != pb.SubmissionStatus_SUBMISSION_STATUS_PASSED {
				t.Fatal("missing runner result")
			}

			if tc.manual {
				manual, err := sessions.SubmitManualReview(reviewer, &pb.SubmitManualReviewRequest{
					SessionId:              current.GetId(),
					CreateRequestId:        uuid.NewString(),
					ExpectedSessionVersion: version,
					Scores:                 []*pb.ReviewScoreInput{{CriterionKey: "quality", ScoreBasisPoints: tc.wantScore}},
					Feedback:               "private feedback",
				})
				requireError(t, err, nil)
				if manual.GetReview().GetReviewerIdentityId() != ext.reviewers[0].String() {
					t.Fatal("wrong reviewer identity")
				}
				version = manual.GetSessionVersion()
			}

			evaluated, err := sessions.CalculateSessionScore(recruiter, &pb.CalculateSessionScoreRequest{
				SessionId:       current.GetId(),
				ExpectedVersion: version,
			})
			requireError(t, err, nil)
			result := evaluated.GetSession().GetResult()
			if result.GetScoreBasisPoints() != tc.wantScore || !result.GetIsPassed() || result.GetAlgorithmVersion() != "v1" ||
				len(result.GetSubmissionIds()) != 1 || result.SubmissionIds[0] != attempt.GetSubmission().GetId() ||
				len(result.GetReviewIds()) != len(reviewers) {
				t.Fatalf("wrong result %v", result)
			}

			reportReq := &pb.GetAssessmentReportRequest{SessionId: current.GetId()}
			report, err := sessions.GetAssessmentReport(recruiter, reportReq)
			requireError(t, err, nil)
			if len(report.GetReport().GetSubmissions()) != 1 || len(report.GetReport().GetReviews()) != len(reviewers) ||
				!proto.Equal(report.GetReport().GetSession(), evaluated.GetSession()) {
				t.Fatal("incomplete report")
			}
			raw := protojson.Format(report)
			if strings.Contains(raw, fileID) || strings.Contains(raw, request.GetSourceCode()) {
				t.Fatal("report exposed hidden test or source")
			}

			_, err = sessions.GetAssessmentReport(candidate, reportReq)
			if status.Code(err) != codes.NotFound {
				t.Fatalf("candidate report access: %v", err)
			}
		})
	}
}
