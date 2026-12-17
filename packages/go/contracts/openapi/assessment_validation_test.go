package openapi

import (
	"strings"
	"testing"

	"buf.build/go/protovalidate"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const assessmentID = "e16fbd01-c912-42b0-9a7a-f57acf31e334"
const assessmentOtherID = "f16fbd01-c912-42b0-9a7a-f57acf31e334"

func checkAssessmentInput(t *testing.T, value proto.Message, invalid bool) {
	t.Helper()
	err := value.(interface{ ValidateAll() error }).ValidateAll()
	if err == nil {
		err = protovalidate.Validate(value)
	}
	if (err != nil) != invalid {
		t.Fatalf("unexpected validation result: %v", err)
	}
}

func TestCreateTemplateRequestValidation(t *testing.T) {
	for _, tt := range []struct {
		name    string
		change  func(*pb.CreateTemplateRequest)
		invalid bool
	}{
		{name: "incomplete draft is allowed"},
		{name: "missing company", change: func(r *pb.CreateTemplateRequest) { r.CompanyId = "" }, invalid: true},
		{name: "malformed operation ID", change: func(r *pb.CreateTemplateRequest) { r.CreateRequestId = "bad" }, invalid: true},
		{name: "empty title", change: func(r *pb.CreateTemplateRequest) { r.Title = "" }, invalid: true},
		{name: "title exceeds bound", change: func(r *pb.CreateTemplateRequest) { r.Title = strings.Repeat("a", 301) }, invalid: true},
		{name: "unknown assessment type", change: func(r *pb.CreateTemplateRequest) {
			r.InitialRevision = &pb.DraftRevisionInput{AssessmentType: pb.AssessmentType(100)}
		}, invalid: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := &pb.CreateTemplateRequest{CreateRequestId: assessmentID, CompanyId: assessmentID, Title: "Backend exercise"}
			if tt.change != nil {
				tt.change(request)
			}
			checkAssessmentInput(t, request, tt.invalid)
		})
	}
}

func TestDraftRevisionInputValidation(t *testing.T) {
	for _, tt := range []struct {
		name      string
		minutes   *uint32
		threshold *uint32
		invalid   bool
	}{
		{name: "missing draft settings"},
		{name: "minimum time", minutes: proto.Uint32(10), threshold: proto.Uint32(0)},
		{name: "maximum time and threshold", minutes: proto.Uint32(4320), threshold: proto.Uint32(10000)},
		{name: "too short", minutes: proto.Uint32(9), invalid: true},
		{name: "too long", minutes: proto.Uint32(4321), invalid: true},
		{name: "threshold over 100 percent", threshold: proto.Uint32(10001), invalid: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			checkAssessmentInput(t, &pb.DraftRevisionInput{TimeLimitMinutes: tt.minutes, PassingThresholdBasisPoints: tt.threshold}, tt.invalid)
		})
	}
}

func TestScoringPolicyInputValidation(t *testing.T) {
	criterion := func(key string) *pb.ScoringCriterionInput {
		return &pb.ScoringCriterionInput{Key: key, Title: "Correctness", WeightBasisPoints: 10000}
	}
	for _, tt := range []struct {
		name    string
		request *pb.ScoringPolicyInput
		invalid bool
	}{
		{name: "strict auto", request: &pb.ScoringPolicyInput{AlgorithmVersion: "v1", Strategy: &pb.ScoringPolicyInput_StrictAuto{StrictAuto: &pb.StrictAutoScoringInput{}}}},
		{name: "missing strategy", request: &pb.ScoringPolicyInput{AlgorithmVersion: "v1"}, invalid: true},
		{name: "missing algorithm version", request: &pb.ScoringPolicyInput{Strategy: &pb.ScoringPolicyInput_StrictAuto{StrictAuto: &pb.StrictAutoScoringInput{}}}, invalid: true},
		{name: "weighted", request: &pb.ScoringPolicyInput{AlgorithmVersion: "v1", Strategy: &pb.ScoringPolicyInput_Weighted{Weighted: &pb.WeightedScoringInput{AutomaticWeightBasisPoints: 7000, ManualWeightBasisPoints: 3000, Criteria: []*pb.ScoringCriterionInput{criterion("correctness")}}}}},
		{name: "incorrect total weight", request: &pb.ScoringPolicyInput{AlgorithmVersion: "v1", Strategy: &pb.ScoringPolicyInput_Weighted{Weighted: &pb.WeightedScoringInput{AutomaticWeightBasisPoints: 7000, ManualWeightBasisPoints: 2000}}}, invalid: true},
		{name: "duplicate criterion", request: &pb.ScoringPolicyInput{AlgorithmVersion: "v1", Strategy: &pb.ScoringPolicyInput_Weighted{Weighted: &pb.WeightedScoringInput{AutomaticWeightBasisPoints: 7000, ManualWeightBasisPoints: 3000, Criteria: []*pb.ScoringCriterionInput{criterion("correctness"), criterion("correctness")}}}}, invalid: true},
		{name: "rubric", request: &pb.ScoringPolicyInput{AlgorithmVersion: "v1", Strategy: &pb.ScoringPolicyInput_LiveCodingRubric{LiveCodingRubric: &pb.LiveCodingRubricInput{Criteria: []*pb.ScoringCriterionInput{criterion("correctness")}}}}},
		{name: "empty rubric", request: &pb.ScoringPolicyInput{AlgorithmVersion: "v1", Strategy: &pb.ScoringPolicyInput_LiveCodingRubric{LiveCodingRubric: &pb.LiveCodingRubricInput{}}}, invalid: true},
	} {
		t.Run(tt.name, func(t *testing.T) { checkAssessmentInput(t, tt.request, tt.invalid) })
	}
}

func TestUpdateRevisionRequestValidation(t *testing.T) {
	for _, tt := range []struct {
		name    string
		change  func(*pb.UpdateRevisionRequest)
		invalid bool
	}{
		{name: "empty task list in draft"},
		{name: "two tasks", change: func(r *pb.UpdateRevisionRequest) {
			r.Tasks = []*pb.AssessmentTaskInput{{Id: assessmentID, Title: "First", MaxScoreHundredths: 10000}, {Id: assessmentOtherID, Title: "Second", MaxScoreHundredths: 10000, Position: 1}}
		}},
		{name: "duplicate task ID", change: func(r *pb.UpdateRevisionRequest) {
			r.Tasks = []*pb.AssessmentTaskInput{{Id: assessmentID, Title: "First", MaxScoreHundredths: 10000}, {Id: assessmentID, Title: "Second", MaxScoreHundredths: 10000, Position: 1}}
		}, invalid: true},
		{name: "duplicate position", change: func(r *pb.UpdateRevisionRequest) {
			r.Tasks = []*pb.AssessmentTaskInput{{Id: assessmentID, Title: "First", MaxScoreHundredths: 10000}, {Id: assessmentOtherID, Title: "Second", MaxScoreHundredths: 10000}}
		}, invalid: true},
		{name: "zero task score", change: func(r *pb.UpdateRevisionRequest) {
			r.Tasks = []*pb.AssessmentTaskInput{{Id: assessmentID, Title: "First"}}
		}, invalid: true},
		{name: "missing configuration", change: func(r *pb.UpdateRevisionRequest) { r.Configuration = nil }, invalid: true},
		{name: "missing CAS guard", change: func(r *pb.UpdateRevisionRequest) { r.ExpectedVersion = 0 }, invalid: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := &pb.UpdateRevisionRequest{TemplateId: assessmentID, RevisionId: assessmentID, ExpectedVersion: 1, Configuration: &pb.DraftRevisionInput{}}
			if tt.change != nil {
				tt.change(request)
			}
			checkAssessmentInput(t, request, tt.invalid)
		})
	}
}

func TestSubmitTaskSolutionRequestValidation(t *testing.T) {
	for _, tt := range []struct {
		name    string
		change  func(*pb.SubmitTaskSolutionRequest)
		invalid bool
	}{
		{name: "valid"},
		{name: "maximum source size", change: func(r *pb.SubmitTaskSolutionRequest) { r.SourceCode = strings.Repeat("x", 262144) }},
		{name: "oversized source", change: func(r *pb.SubmitTaskSolutionRequest) { r.SourceCode = strings.Repeat("x", 262145) }, invalid: true},
		{name: "empty solution", change: func(r *pb.SubmitTaskSolutionRequest) { r.SourceCode = "" }, invalid: true},
		{name: "missing session guard", change: func(r *pb.SubmitTaskSolutionRequest) { r.ExpectedSessionVersion = 0 }, invalid: true},
		{name: "missing operation ID", change: func(r *pb.SubmitTaskSolutionRequest) { r.CreateRequestId = "" }, invalid: true},
		{name: "invalid language", change: func(r *pb.SubmitTaskSolutionRequest) { r.Language = "go run" }, invalid: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := &pb.SubmitTaskSolutionRequest{SessionId: assessmentID, TaskId: assessmentID, CreateRequestId: assessmentID, ExpectedSessionVersion: 1, Language: "go", SourceCode: "package main"}
			if tt.change != nil {
				tt.change(request)
			}
			checkAssessmentInput(t, request, tt.invalid)
		})
	}
}

func TestSubmitManualReviewRequestValidation(t *testing.T) {
	for _, tt := range []struct {
		name    string
		scores  []*pb.ReviewScoreInput
		invalid bool
	}{
		{name: "zero score", scores: []*pb.ReviewScoreInput{{CriterionKey: "correctness", ScoreBasisPoints: 0}}},
		{name: "full score", scores: []*pb.ReviewScoreInput{{CriterionKey: "correctness", ScoreBasisPoints: 10000}}},
		{name: "score outside range", scores: []*pb.ReviewScoreInput{{CriterionKey: "correctness", ScoreBasisPoints: 10001}}, invalid: true},
		{name: "missing scores", invalid: true},
		{name: "duplicate criterion", scores: []*pb.ReviewScoreInput{{CriterionKey: "correctness"}, {CriterionKey: "correctness"}}, invalid: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			checkAssessmentInput(t, &pb.SubmitManualReviewRequest{SessionId: assessmentID, CreateRequestId: assessmentID, ExpectedSessionVersion: 1, Scores: tt.scores}, tt.invalid)
		})
	}
}

func TestAssessmentCommandInputValidation(t *testing.T) {
	for _, tt := range []struct {
		name    string
		request proto.Message
		invalid bool
	}{
		{name: "assign", request: &pb.AssignAssessmentRequest{CreateRequestId: assessmentID, RevisionId: assessmentID, CandidateId: assessmentOtherID, ApplicationId: assessmentID, ValidUntil: timestamppb.Now()}},
		{name: "missing deadline", request: &pb.AssignAssessmentRequest{CreateRequestId: assessmentID, RevisionId: assessmentID, CandidateId: assessmentOtherID, ApplicationId: assessmentID}, invalid: true},
		{name: "start", request: &pb.StartSessionRequest{SessionId: assessmentID, ExpectedVersion: 1}},
		{name: "start without version", request: &pb.StartSessionRequest{SessionId: assessmentID}, invalid: true},
		{name: "finalize", request: &pb.FinalizeSessionRequest{SessionId: assessmentID, ExpectedVersion: 1}},
		{name: "publish", request: &pb.PublishRevisionRequest{TemplateId: assessmentID, RevisionId: assessmentID, ExpectedVersion: 1}},
		{name: "calculate", request: &pb.CalculateSessionScoreRequest{SessionId: assessmentID, ExpectedVersion: 1}},
		{name: "report page too large", request: &pb.GetAssessmentReportRequest{SessionId: assessmentID, PageSize: 101}, invalid: true},
		{name: "invalid session status filter", request: &pb.GetMyAssignedAssessmentsRequest{Statuses: []pb.SessionStatus{pb.SessionStatus_SESSION_STATUS_UNSPECIFIED}}, invalid: true},
	} {
		t.Run(tt.name, func(t *testing.T) { checkAssessmentInput(t, tt.request, tt.invalid) })
	}
}

func TestAssessmentCandidateViewsHidePrivateData(t *testing.T) {
	for _, tt := range []struct {
		name    string
		message proto.Message
	}{
		{"start", &pb.StartSessionResponse{}},
		{"details", &pb.GetSessionDetailsResponse{}},
		{"submission", &pb.PollSubmissionResultResponse{}},
		{"report", &pb.GetAssessmentReportResponse{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			seen := map[protoreflect.FullName]bool{}
			var walk func(protoreflect.MessageDescriptor)
			walk = func(message protoreflect.MessageDescriptor) {
				if seen[message.FullName()] {
					return
				}
				seen[message.FullName()] = true
				for i := 0; i < message.Fields().Len(); i++ {
					field := message.Fields().Get(i)
					switch string(field.Name()) {
					case "test_suite_file_id", "source_code", "runner_operation_id", "stdout", "stderr":
						t.Errorf("private field leaked: %s", field.FullName())
					}
					if field.Message() != nil {
						walk(field.Message())
					}
				}
			}
			walk(tt.message.ProtoReflect().Descriptor())
		})
	}
}
