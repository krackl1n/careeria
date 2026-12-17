package business

import (
	assessmentpb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	candidatepb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	communicationpb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	companypb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	filepb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	hiringpb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	notificationpb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	vacancypb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"google.golang.org/grpc"
)

type Connections struct {
	Assessment    grpc.ClientConnInterface
	Candidate     grpc.ClientConnInterface
	Company       grpc.ClientConnInterface
	Vacancy       grpc.ClientConnInterface
	Hiring        grpc.ClientConnInterface
	Notification  grpc.ClientConnInterface
	File          grpc.ClientConnInterface
	Communication grpc.ClientConnInterface
}
type Clients struct {
	AssessmentTemplateService assessmentpb.AssessmentTemplateServiceClient
	SessionExecutionService   assessmentpb.SessionExecutionServiceClient
	CandidateProfileService   candidatepb.CandidateProfileServiceClient
	CandidateQueryService     candidatepb.CandidateQueryServiceClient
	ResumeService             candidatepb.ResumeServiceClient
	MembershipService         companypb.MembershipServiceClient
	CompanyService            companypb.CompanyServiceClient
	VacancyService            vacancypb.VacancyServiceClient
	VacancyQueryService       vacancypb.VacancyQueryServiceClient
	ApplicationService        hiringpb.ApplicationServiceClient
	InterviewService          hiringpb.InterviewServiceClient
	OfferService              hiringpb.OfferServiceClient
	NotificationService       notificationpb.NotificationServiceClient
	FileUploadService         filepb.FileUploadServiceClient
	FileBindingService        filepb.FileBindingServiceClient
	ConversationService       communicationpb.ConversationServiceClient
	MessagingService          communicationpb.MessagingServiceClient
}

func New(connections Connections) *Clients {
	out := &Clients{}
	if connections.Assessment != nil {
		out.AssessmentTemplateService = assessmentpb.NewAssessmentTemplateServiceClient(connections.Assessment)
		out.SessionExecutionService = assessmentpb.NewSessionExecutionServiceClient(connections.Assessment)
	}
	if connections.Candidate != nil {
		out.CandidateProfileService = candidatepb.NewCandidateProfileServiceClient(connections.Candidate)
		out.CandidateQueryService = candidatepb.NewCandidateQueryServiceClient(connections.Candidate)
		out.ResumeService = candidatepb.NewResumeServiceClient(connections.Candidate)
	}
	if connections.Company != nil {
		out.MembershipService = companypb.NewMembershipServiceClient(connections.Company)
		out.CompanyService = companypb.NewCompanyServiceClient(connections.Company)
	}
	if connections.Vacancy != nil {
		out.VacancyService = vacancypb.NewVacancyServiceClient(connections.Vacancy)
		out.VacancyQueryService = vacancypb.NewVacancyQueryServiceClient(connections.Vacancy)
	}
	if connections.Hiring != nil {
		out.ApplicationService = hiringpb.NewApplicationServiceClient(connections.Hiring)
		out.InterviewService = hiringpb.NewInterviewServiceClient(connections.Hiring)
		out.OfferService = hiringpb.NewOfferServiceClient(connections.Hiring)
	}
	if connections.Notification != nil {
		out.NotificationService = notificationpb.NewNotificationServiceClient(connections.Notification)
	}
	if connections.File != nil {
		out.FileUploadService = filepb.NewFileUploadServiceClient(connections.File)
		out.FileBindingService = filepb.NewFileBindingServiceClient(connections.File)
	}
	if connections.Communication != nil {
		out.ConversationService = communicationpb.NewConversationServiceClient(connections.Communication)
		out.MessagingService = communicationpb.NewMessagingServiceClient(connections.Communication)
	}
	return out
}
