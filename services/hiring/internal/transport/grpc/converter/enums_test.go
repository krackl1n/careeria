package converter

import (
	"strings"
	"testing"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestPipelineStageFromProto(t *testing.T) {
	for number, name := range pb.PipelineStage_name {
		t.Run(name, func(t *testing.T) {
			value, err := PipelineStageFromProto(pb.PipelineStage(number))
			if number == 0 {
				if status.Code(err) != codes.InvalidArgument {
					t.Fatal(err)
				}
				return
			}
			if err != nil || string(value) != strings.TrimPrefix(name, "PIPELINE_STAGE_") {
				t.Fatalf("value=%v,error=%v", value, err)
			}
		})
	}
}

func TestPipelineStageToProto(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value a.PipelineStage
		want  pb.PipelineStage
		valid bool
	}{
		{"APPLIED", a.PipelineStage("APPLIED"), pb.PipelineStage_PIPELINE_STAGE_APPLIED, true},
		{"SCREENING", a.PipelineStage("SCREENING"), pb.PipelineStage_PIPELINE_STAGE_SCREENING, true},
		{
			"TECH_ASSESSMENT",
			a.PipelineStage("TECH_ASSESSMENT"),
			pb.PipelineStage_PIPELINE_STAGE_TECH_ASSESSMENT,
			true,
		},
		{"INTERVIEW", a.PipelineStage("INTERVIEW"), pb.PipelineStage_PIPELINE_STAGE_INTERVIEW, true},
		{
			"OFFER_PENDING",
			a.PipelineStage("OFFER_PENDING"),
			pb.PipelineStage_PIPELINE_STAGE_OFFER_PENDING,
			true,
		},
		{
			"OFFER_ACCEPTED",
			a.PipelineStage("OFFER_ACCEPTED"),
			pb.PipelineStage_PIPELINE_STAGE_OFFER_ACCEPTED,
			true,
		},
		{"HIRED", a.PipelineStage("HIRED"), pb.PipelineStage_PIPELINE_STAGE_HIRED, true},
		{"REJECTED", a.PipelineStage("REJECTED"), pb.PipelineStage_PIPELINE_STAGE_REJECTED, true},
		{"WITHDRAWN", a.PipelineStage("WITHDRAWN"), pb.PipelineStage_PIPELINE_STAGE_WITHDRAWN, true},
		{"unknown", a.PipelineStage("unknown"), 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := PipelineStageToProto(tc.value)
			if tc.valid {
				if err != nil || got != tc.want {
					t.Fatalf("got=%v,error=%v", got, err)
				}
			} else if status.Code(err) != codes.Internal {
				t.Fatal(err)
			}
		})
	}
}

func TestInterviewTypeFromProto(t *testing.T) {
	for number, name := range pb.InterviewType_name {
		t.Run(name, func(t *testing.T) {
			value, err := InterviewTypeFromProto(pb.InterviewType(number))
			if number == 0 {
				if status.Code(err) != codes.InvalidArgument {
					t.Fatal(err)
				}
				return
			}
			if err != nil || string(value) != strings.TrimPrefix(name, "INTERVIEW_TYPE_") {
				t.Fatalf("value=%v,error=%v", value, err)
			}
		})
	}
}

func TestInterviewTypeToProto(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value i.InterviewType
		want  pb.InterviewType
		valid bool
	}{
		{"SCREENING", i.InterviewType("SCREENING"), pb.InterviewType_INTERVIEW_TYPE_SCREENING, true},
		{"TECHNICAL", i.InterviewType("TECHNICAL"), pb.InterviewType_INTERVIEW_TYPE_TECHNICAL, true},
		{
			"SYSTEM_DESIGN",
			i.InterviewType("SYSTEM_DESIGN"),
			pb.InterviewType_INTERVIEW_TYPE_SYSTEM_DESIGN,
			true,
		},
		{"BEHAVIORAL", i.InterviewType("BEHAVIORAL"), pb.InterviewType_INTERVIEW_TYPE_BEHAVIORAL, true},
		{"BAR_RAISER", i.InterviewType("BAR_RAISER"), pb.InterviewType_INTERVIEW_TYPE_BAR_RAISER, true},
		{"EXECUTIVE", i.InterviewType("EXECUTIVE"), pb.InterviewType_INTERVIEW_TYPE_EXECUTIVE, true},
		{"unknown", i.InterviewType("unknown"), 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := InterviewTypeToProto(tc.value)
			if tc.valid {
				if err != nil || got != tc.want {
					t.Fatalf("got=%v,error=%v", got, err)
				}
			} else if status.Code(err) != codes.Internal {
				t.Fatal(err)
			}
		})
	}
}

func TestMeetingFormatFromProto(t *testing.T) {
	for number, name := range pb.MeetingFormat_name {
		t.Run(name, func(t *testing.T) {
			value, err := MeetingFormatFromProto(pb.MeetingFormat(number))
			if number == 0 {
				if status.Code(err) != codes.InvalidArgument {
					t.Fatal(err)
				}
				return
			}
			if err != nil || string(value) != strings.TrimPrefix(name, "MEETING_FORMAT_") {
				t.Fatalf("value=%v,error=%v", value, err)
			}
		})
	}
}

func TestMeetingFormatToProto(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value i.MeetingFormat
		want  pb.MeetingFormat
		valid bool
	}{
		{
			"ONLINE_LIVEKIT",
			i.MeetingFormat("ONLINE_LIVEKIT"),
			pb.MeetingFormat_MEETING_FORMAT_ONLINE_LIVEKIT,
			true,
		},
		{"ONSITE", i.MeetingFormat("ONSITE"), pb.MeetingFormat_MEETING_FORMAT_ONSITE, true},
		{
			"EXTERNAL_LINK",
			i.MeetingFormat("EXTERNAL_LINK"),
			pb.MeetingFormat_MEETING_FORMAT_EXTERNAL_LINK,
			true,
		},
		{"unknown", i.MeetingFormat("unknown"), 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := MeetingFormatToProto(tc.value)
			if tc.valid {
				if err != nil || got != tc.want {
					t.Fatalf("got=%v,error=%v", got, err)
				}
			} else if status.Code(err) != codes.Internal {
				t.Fatal(err)
			}
		})
	}
}

func TestParticipantRoleFromProto(t *testing.T) {
	for number, name := range pb.ParticipantRole_name {
		t.Run(name, func(t *testing.T) {
			value, err := ParticipantRoleFromProto(pb.ParticipantRole(number))
			if number == 0 {
				if status.Code(err) != codes.InvalidArgument {
					t.Fatal(err)
				}
				return
			}
			if err != nil || string(value) != strings.TrimPrefix(name, "PARTICIPANT_ROLE_") {
				t.Fatalf("value=%v,error=%v", value, err)
			}
		})
	}
}

func TestParticipantRoleToProto(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value i.ParticipantRole
		want  pb.ParticipantRole
		valid bool
	}{
		{
			"LEAD_INTERVIEWER",
			i.ParticipantRole("LEAD_INTERVIEWER"),
			pb.ParticipantRole_PARTICIPANT_ROLE_LEAD_INTERVIEWER,
			true,
		},
		{
			"INTERVIEWER",
			i.ParticipantRole("INTERVIEWER"),
			pb.ParticipantRole_PARTICIPANT_ROLE_INTERVIEWER,
			true,
		},
		{
			"HIRING_MANAGER",
			i.ParticipantRole("HIRING_MANAGER"),
			pb.ParticipantRole_PARTICIPANT_ROLE_HIRING_MANAGER,
			true,
		},
		{"RECRUITER", i.ParticipantRole("RECRUITER"), pb.ParticipantRole_PARTICIPANT_ROLE_RECRUITER, true},
		{
			"BAR_RAISER",
			i.ParticipantRole("BAR_RAISER"),
			pb.ParticipantRole_PARTICIPANT_ROLE_BAR_RAISER,
			true,
		},
		{"OBSERVER", i.ParticipantRole("OBSERVER"), pb.ParticipantRole_PARTICIPANT_ROLE_OBSERVER, true},
		{"CANDIDATE", i.ParticipantRole("CANDIDATE"), pb.ParticipantRole_PARTICIPANT_ROLE_CANDIDATE, true},
		{"unknown", i.ParticipantRole("unknown"), 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParticipantRoleToProto(tc.value)
			if tc.valid {
				if err != nil || got != tc.want {
					t.Fatalf("got=%v,error=%v", got, err)
				}
			} else if status.Code(err) != codes.Internal {
				t.Fatal(err)
			}
		})
	}
}
