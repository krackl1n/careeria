package application

import (
	"context"
	"errors"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"github.com/krackl1n/careeria/services/hiring/internal/domain/readmodel"
)

type Service interface {
	EditSubmission(context.Context, uuid.UUID, uuid.UUID, int64, a.Submission, bool) error
	ReviewApplication(context.Context, uuid.UUID, uuid.UUID, int64, string) error
	ListReviews(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) ([]*a.JobApplication, uuid.UUID, error)
	ListApplications(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) ([]*a.JobApplication, uuid.UUID, error)
	ApplyVacancy(ctx context.Context, vacancyID uuid.UUID, candidateID uuid.UUID, actorID uuid.UUID, submission a.Submission) (uuid.UUID, error)
	ChangeStage(
		ctx context.Context,
		applicationID uuid.UUID,
		actorID uuid.UUID,
		expectedVersion int64,
		stage a.PipelineStage,
		reason string,
	) error
	RejectApplication(
		ctx context.Context,
		applicationID uuid.UUID,
		actorID uuid.UUID,
		expectedVersion int64,
		code a.RejectCode,
		comment string,
	) error
	WithdrawApplication(
		ctx context.Context,
		applicationID uuid.UUID,
		actorID uuid.UUID,
		expectedVersion int64,
		reason string,
	) error
	GetApplication(ctx context.Context, applicationID uuid.UUID, actorID uuid.UUID) (*a.JobApplication, error)
	GetPipelineHistory(ctx context.Context, applicationID uuid.UUID, actorID uuid.UUID) (*readmodel.PipelineHistory, error)
}

type Handler struct {
	pb.UnimplementedApplicationServiceServer
	service Service
}

func NewHandler(service Service) (*Handler, error) {
	if service == nil {
		return nil, errors.New("application service is required")
	}
	return &Handler{service: service}, nil
}
