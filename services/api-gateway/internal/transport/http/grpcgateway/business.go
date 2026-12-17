package grpcgateway

import (
	"context"
	"fmt"

	gatewayruntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	assessmentpb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	candidatepb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	communicationpb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	companypb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	filepb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	hiringpb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	notificationpb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	vacancypb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	business "github.com/krackl1n/careeria/services/api-gateway/internal/integrations/business"
)

func registerBusiness(ctx context.Context, mux *gatewayruntime.ServeMux, clients *business.Clients) error {
	if clients == nil {
		return nil
	}
	if clients.AssessmentTemplateService != nil {
		if err := assessmentpb.RegisterAssessmentTemplateServiceHandlerClient(ctx, mux, clients.AssessmentTemplateService); err != nil {
			return fmt.Errorf("register AssessmentTemplateService: %w", err)
		}
	}
	if clients.SessionExecutionService != nil {
		if err := assessmentpb.RegisterSessionExecutionServiceHandlerClient(ctx, mux, clients.SessionExecutionService); err != nil {
			return fmt.Errorf("register SessionExecutionService: %w", err)
		}
	}
	if clients.CandidateProfileService != nil {
		if err := candidatepb.RegisterCandidateProfileServiceHandlerClient(ctx, mux, clients.CandidateProfileService); err != nil {
			return fmt.Errorf("register CandidateProfileService: %w", err)
		}
	}
	if clients.CandidateQueryService != nil {
		if err := candidatepb.RegisterCandidateQueryServiceHandlerClient(ctx, mux, clients.CandidateQueryService); err != nil {
			return fmt.Errorf("register CandidateQueryService: %w", err)
		}
	}
	if clients.ResumeService != nil {
		if err := candidatepb.RegisterResumeServiceHandlerClient(ctx, mux, clients.ResumeService); err != nil {
			return fmt.Errorf("register ResumeService: %w", err)
		}
	}
	if clients.MembershipService != nil {
		if err := companypb.RegisterMembershipServiceHandlerClient(ctx, mux, clients.MembershipService); err != nil {
			return fmt.Errorf("register MembershipService: %w", err)
		}
	}
	if clients.CompanyService != nil {
		if err := companypb.RegisterCompanyServiceHandlerClient(ctx, mux, clients.CompanyService); err != nil {
			return fmt.Errorf("register CompanyService: %w", err)
		}
	}
	if clients.VacancyService != nil {
		if err := vacancypb.RegisterVacancyServiceHandlerClient(ctx, mux, clients.VacancyService); err != nil {
			return fmt.Errorf("register VacancyService: %w", err)
		}
	}
	if clients.VacancyQueryService != nil {
		if err := vacancypb.RegisterVacancyQueryServiceHandlerClient(ctx, mux, clients.VacancyQueryService); err != nil {
			return fmt.Errorf("register VacancyQueryService: %w", err)
		}
	}
	if clients.ApplicationService != nil {
		if err := hiringpb.RegisterApplicationServiceHandlerClient(ctx, mux, clients.ApplicationService); err != nil {
			return fmt.Errorf("register ApplicationService: %w", err)
		}
	}
	if clients.InterviewService != nil {
		if err := hiringpb.RegisterInterviewServiceHandlerClient(ctx, mux, clients.InterviewService); err != nil {
			return fmt.Errorf("register InterviewService: %w", err)
		}
	}
	if clients.OfferService != nil {
		if err := hiringpb.RegisterOfferServiceHandlerClient(ctx, mux, clients.OfferService); err != nil {
			return fmt.Errorf("register OfferService: %w", err)
		}
	}
	if clients.NotificationService != nil {
		if err := notificationpb.RegisterNotificationServiceHandlerClient(ctx, mux, clients.NotificationService); err != nil {
			return fmt.Errorf("register NotificationService: %w", err)
		}
	}
	if clients.FileUploadService != nil {
		if err := filepb.RegisterFileUploadServiceHandlerClient(ctx, mux, clients.FileUploadService); err != nil {
			return fmt.Errorf("register FileUploadService: %w", err)
		}
	}
	if clients.FileBindingService != nil {
		if err := filepb.RegisterFileBindingServiceHandlerClient(ctx, mux, clients.FileBindingService); err != nil {
			return fmt.Errorf("register FileBindingService: %w", err)
		}
	}
	if clients.ConversationService != nil {
		if err := communicationpb.RegisterConversationServiceHandlerClient(ctx, mux, clients.ConversationService); err != nil {
			return fmt.Errorf("register ConversationService: %w", err)
		}
	}
	if clients.MessagingService != nil {
		if err := communicationpb.RegisterMessagingServiceHandlerClient(ctx, mux, clients.MessagingService); err != nil {
			return fmt.Errorf("register MessagingService: %w", err)
		}
	}
	return nil
}
