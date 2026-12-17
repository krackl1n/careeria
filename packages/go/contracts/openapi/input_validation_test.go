package openapi

import (
	"strings"
	"testing"

	validate "github.com/envoyproxy/protoc-gen-validate/validate"
	assessment "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	candidate "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	communication "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	company "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	file "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	hiring "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	notification "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	vacancy "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestResponseModelsHaveNoInputConstraints(t *testing.T) {
	for _, tt := range []struct {
		name string
		file protoreflect.FileDescriptor
	}{
		{"assessment", assessment.File_careeria_assessment_v1_assessment_proto},
		{"communication", communication.File_careeria_communication_v1_communication_proto},
		{"candidate", candidate.File_careeria_candidate_v1_candidate_proto},
		{"company", company.File_careeria_company_v1_company_proto},
		{"file", file.File_careeria_file_v1_file_proto},
		{"vacancy", vacancy.File_careeria_vacancy_v1_vacancy_proto},
		{"hiring", hiring.File_careeria_hiring_v1_hiring_proto},
		{"notification", notification.File_careeria_notification_v1_notification_proto},
	} {
		t.Run(tt.name, func(t *testing.T) {
			messages := tt.file.Messages()
			for i := 0; i < messages.Len(); i++ {
				fields := messages.Get(i).Fields()
				for j := 0; j < fields.Len(); j++ {
					if proto.HasExtension(fields.Get(j).Options(), validate.E_Rules) {
						t.Errorf("response model has input validation: %s", fields.Get(j).FullName())
					}
				}
			}
		})
	}
}
func TestRPCInputValidation(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input interface{ ValidateAll() error }
		valid bool
	}{
		{"valid profile", &candidate.CreateProfileRequest{CreateRequestId: "e16fbd01-c912-42b0-9a7a-f57acf31e334", Details: &candidate.ProfileDetailsInput{DisplayName: "Candidate"}}, true},
		{"long name", &candidate.CreateProfileRequest{CreateRequestId: "e16fbd01-c912-42b0-9a7a-f57acf31e334", Details: &candidate.ProfileDetailsInput{DisplayName: strings.Repeat("a", 201)}}, false},
		{"missing profile details", &candidate.CreateProfileRequest{CreateRequestId: "e16fbd01-c912-42b0-9a7a-f57acf31e334"}, false},
		{"invalid nested skill", &candidate.SetSkillsRequest{CandidateId: "e16fbd01-c912-42b0-9a7a-f57acf31e334", ExpectedProfileVersion: 1, ExpectedVersion: 1, Skills: []*candidate.CandidateSkillInput{{SkillKey: "go", DisplayName: ""}}}, false},
		{"valid vacancy", &vacancy.CreateDraftVacancyRequest{CreateRequestId: "e16fbd01-c912-42b0-9a7a-f57acf31e334", CompanyId: "e16fbd01-c912-42b0-9a7a-f57acf31e334", Details: &vacancy.VacancyDetailsInput{Title: "Engineer", WorkFormat: vacancy.WorkFormat_WORK_FORMAT_REMOTE}}, true},
		{"invalid vacancy title", &vacancy.CreateDraftVacancyRequest{CreateRequestId: "e16fbd01-c912-42b0-9a7a-f57acf31e334", CompanyId: "e16fbd01-c912-42b0-9a7a-f57acf31e334", Details: &vacancy.VacancyDetailsInput{Title: "", WorkFormat: vacancy.WorkFormat_WORK_FORMAT_REMOTE}}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.input.ValidateAll(); (err == nil) != tt.valid {
				t.Fatalf("unexpected validation result: %v", err)
			}
		})
	}
}
